package main

import (
	"aadn/internal/adapters/files"
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aadn/internal/application"
	"aadn/internal/domain/compare"
	"aadn/internal/domain/ids"
	"aadn/internal/errs"

	"aadn/internal/domain/snapshot"
	"aadn/internal/domain/taxonomy"
)

const (
	binVersion     = "0.1.0-alpha"
	defaultTaxPath = "taxonomy/taxonomy-v0.1.json"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(errs.ExitCode(err))
	}
}

func run() error {
	if len(os.Args) < 2 {
		usage()
		return errs.Invalid("subcommand required")
	}
	switch os.Args[1] {
	case "version":
		fmt.Printf("9xadn (aadn) %s · taxonomy 0.1\n", binVersion)
		return nil
	case "init":
		return cmdInit(os.Args[2:])
	case "observe":
		return cmdObserve(os.Args[2:])
	case "correct":
		return cmdCorrect(os.Args[2:])
	case "history":
		return cmdHistory(os.Args[2:])
	case "compare":
		return cmdCompare(os.Args[2:])
	case "report":
		return cmdReport(os.Args[2:])
	case "contribute":
		return cmdContribute(os.Args[2:])
	case "delete":
		return cmdDelete(os.Args[2:])
	default:
		usage()
		return errs.Invalid("unknown subcommand: " + os.Args[1])
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `comandos:
  version
  init     --workspace DIR
  observe  --workspace DIR --inventory FILE [--taxonomy FILE] [--save]
  correct  --workspace DIR --snapshot ID --product NAME [--category CAT | --exclude]
  history  --workspace DIR
  compare  --workspace DIR --a ID --b ID
  report   --snapshot FILE
  contribute --snapshot FILE [--environment ENV] [--exclude cat1,cat2] --out FILE
  delete   --workspace DIR --snapshot ID --yes`)
}

func mustWorkspace(dir string) error {
	if dir == "" {
		return errs.Invalid("--workspace required")
	}
	return files.Dir(dir)
}

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	ws := fs.String("workspace", "", "directorio de trabajo")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" {
		return errs.Invalid("--workspace required")
	}
	for _, d := range []string{
		*ws,
		filepath.Join(*ws, "snapshots"),
		filepath.Join(*ws, "contributions"),
		filepath.Join(*ws, "reports"),
	} {
		if err := os.MkdirAll(d, 0700); err != nil {
			return errs.IO("mkdir", err)
		}
		if e := files.Dir(d); e != nil {
			return e
		}
	}
	notice := filepath.Join(*ws, "consent-notice.txt")
	if _, err := os.Stat(notice); os.IsNotExist(err) {
		text := `9xadn — aviso de datos
Este prototipo no escanea el dispositivo, no se conecta a la red y no envía datos.
Solo lee el inventario que el participante selecciona de forma explícita.
Las instantáneas y contribuciones se guardan en esta ubicación.
`
		if err := files.Write(notice, []byte(text), false); err != nil {
			return errs.IO("write notice", err)
		}
	}
	fmt.Println("Solo inventarios seleccionados. Sin escaneo ni red. Las instantáneas son privadas. Contribuir es opcional.")
	return nil
}

func cmdObserve(args []string) error {
	fs := flag.NewFlagSet("observe", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	invPath := fs.String("inventory", "", "")
	taxPath := fs.String("taxonomy", defaultTaxPath, "")
	save := fs.Bool("save", false, "")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" || *invPath == "" {
		return errs.Invalid("--workspace and --inventory required")
	}
	if err := mustWorkspace(*ws); err != nil {
		return err
	}
	tax, err := files.Taxonomy(*taxPath)
	if err != nil {
		return err
	}
	inv, err := files.Inventory(*invPath)
	if err != nil {
		return err
	}
	entries := application.Classify(inv, tax)
	fmt.Println("producto | canónico | estado | categoría | versión | procedencia (permisos sin verificar)")
	for _, e := range entries {
		fmt.Printf("%s | %s | %s | %s | %s | imported_report\n", e.Product, e.CanonicalID, e.ClassificationState, e.Category, e.VersionDeclared)
	}
	if !*save {
		fmt.Println("(vista previa; no se ha guardado)")
		return nil
	}
	id, err := ids.New()
	if err != nil {
		return errs.IO("id", err)
	}
	s := snapshot.Snapshot{
		Schema:            "aadn-snapshot/1",
		CapturedAt:        time.Now().UTC().Format(time.RFC3339),
		LocalSnapshotID:   id,
		TaxonomyVersion:   tax.Version,
		InventoryCoverage: inv.Coverage,
		Entries:           entries,
	}
	path := filepath.Join(*ws, "snapshots", id+".json")
	if err := files.SaveAtomic(path, s); err != nil {
		return err
	}
	fmt.Printf("snapshot_id=%s\n", id)
	return nil
}

func cmdCorrect(args []string) error {
	fs := flag.NewFlagSet("correct", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	origID := fs.String("snapshot", "", "")
	product := fs.String("product", "", "")
	category := fs.String("category", "", "")
	exclude := fs.Bool("exclude", false, "exclude matching entry from new snapshot")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" || *origID == "" || *product == "" {
		return errs.Invalid("--workspace, --snapshot, --product required")
	}
	if *exclude == (*category != "") {
		return errs.Invalid("--category or --exclude required")
	}
	if *category != "" && !taxonomy.ValidCategory(*category) {
		return errs.Invalid("invalid category: ")
	}
	if err := mustWorkspace(*ws); err != nil {
		return err
	}
	orig, err := files.Find(*ws, *origID)
	if err != nil {
		return err
	}
	newID, err := ids.New()
	if err != nil {
		return errs.IO("id", err)
	}

	out := []snapshot.Entry{}
	matched := 0
	for _, e := range orig.Entries {
		if strings.EqualFold(e.Product, *product) {
			matched++
			if *exclude {
				continue
			}
			e.ClassificationState = "user_corrected"
			e.Category = *category
		}
		out = append(out, e)
	}
	if matched == 0 {
		return errs.Invalid("no entry matches product: ")
	}
	corrected := snapshot.Snapshot{
		Schema:            "aadn-snapshot/1",
		CapturedAt:        orig.CapturedAt,
		LocalSnapshotID:   newID,
		TaxonomyVersion:   orig.TaxonomyVersion,
		InventoryCoverage: orig.InventoryCoverage,
		Entries:           out,
		CorrectionOf:      orig.LocalSnapshotID,
	}
	path := filepath.Join(*ws, "snapshots", newID+".json")
	if err := files.SaveAtomic(path, corrected); err != nil {
		return err
	}
	fmt.Printf("snapshot_id=%s\n", newID)
	return nil
}

func cmdHistory(args []string) error {
	fs := flag.NewFlagSet("history", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if err := mustWorkspace(*ws); err != nil {
		return err
	}
	snaps, err := files.List(filepath.Join(*ws, "snapshots"))
	if err != nil {
		return err
	}
	for _, s := range snaps {
		corr := ""
		if s.CorrectionOf != "" {
			corr = " correction_of=" + s.CorrectionOf
		}
		fmt.Printf("%s | %s | coverage=%s | entries=%d%s\n",
			s.LocalSnapshotID, s.CapturedAt, s.InventoryCoverage, len(s.Entries), corr)
	}
	return nil
}

func cmdCompare(args []string) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	a := fs.String("a", "", "")
	b := fs.String("b", "", "")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" || *a == "" || *b == "" {
		return errs.Invalid("--workspace, --a, --b required")
	}
	if err := mustWorkspace(*ws); err != nil {
		return err
	}
	sa, err := files.Find(*ws, *a)
	if err != nil {
		return err
	}
	sb, err := files.Find(*ws, *b)
	if err != nil {
		return err
	}
	d := compare.Compare(sa, sb)
	out, _ := json.MarshalIndent(d, "", "  ")
	fmt.Println(string(out))
	fmt.Println("\nNota: una baja significa que el producto ya no figura en el inventario comparado; no demuestra desinstalación.")
	return nil
}

func cmdReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	p := fs.String("snapshot", "", "")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *p == "" {
		return errs.Invalid("--snapshot required")
	}
	s, err := files.Load(*p)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	fmt.Println(string(b))
	return nil
}

func cmdContribute(args []string) error {
	fs := flag.NewFlagSet("contribute", flag.ContinueOnError)
	snapPath := fs.String("snapshot", "", "")
	env := fs.String("environment", "", "desktop|server|cloud_declared|other|unknown")
	exclude := fs.String("exclude", "", "comma-separated categories")
	out := fs.String("out", "", "output JSON file")

	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *snapPath == "" {
		return errs.Invalid("--snapshot required")
	}
	s, err := files.Load(*snapPath)
	if err != nil {
		return err
	}
	var ex []string
	if *exclude != "" {
		ex = strings.Split(*exclude, ",")
	}
	review := func(body string) bool {
		if _, e := fmt.Println("Contrato y taxonomía para compatibilidad, ID aleatorio para duplicados, mes UTC, cobertura, entorno y recuentos para estadísticas. Nada se envía por red."); e != nil {
			return false
		}
		if _, e := fmt.Println(body); e != nil || *out == "" {
			return false
		}
		if _, e := fmt.Println("Escriba EXPORTAR para guardar esta copia:"); e != nil {
			return false
		}
		line, e := bufio.NewReader(os.Stdin).ReadSlice('\n')
		return e == nil && strings.TrimSpace(string(line)) == "EXPORTAR"
	}
	err = application.Contribute(s, *env, ex, review, func(b []byte) error { return files.Write(*out, b, false) })
	if *out == "" && errs.ExitCode(err) == 5 {
		return nil
	}
	return err
}

func cmdDelete(args []string) error {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	id := fs.String("snapshot", "", "")
	yes := fs.Bool("yes", false, "")
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" || *id == "" {
		return errs.Invalid("--workspace and --snapshot required")
	}
	if err := mustWorkspace(*ws); err != nil {
		return err
	}
	if err := ids.Validate(*id); err != nil {
		return errs.InvalidW("snapshot id", err)
	}
	path := filepath.Join(*ws, "snapshots", *id+".json")
	if _, err := files.Find(*ws, *id); err != nil {
		return err
	}
	if !*yes {
		fmt.Println("se borraría", *id)
		return errs.Cancel("confirm with --yes")
	}
	if err := os.Remove(path); err != nil {
		return errs.IO("remove", err)
	}
	fmt.Printf("borrada instantánea local: %s\n", *id)
	fmt.Println("Borrar una copia local no retira archivos compartidos previamente.")
	return nil
}
