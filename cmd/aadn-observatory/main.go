package main

import (
	"aadn/internal/adapters/files"
	"aadn/internal/application"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"aadn/internal/adapters/aggregate"
	"aadn/internal/adapters/report"
	"aadn/internal/domain/ids"
	"aadn/internal/errs"
)

const binVersion = "0.1.0-alpha"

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
		fmt.Printf("9xadn (aadn-observatory) %s\n", binVersion)
		return nil
	case "import":
		return cmdImport(os.Args[2:])
	case "report":
		return cmdReport(os.Args[2:])
	case "exclude":
		return cmdExclude(os.Args[2:])
	default:
		usage()
		return errs.Invalid("unknown subcommand: ")
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `9xadn-observatory — comandos:
  version
  import  --workspace DIR FILE [FILE...]
  report  --workspace DIR [--out FILE] [--format json|html]
  exclude --workspace DIR --id CONTRIBUTION_ID`)
}

func cmdImport(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" {
		return errs.Invalid("--workspace required")
	}
	files := fs.Args()
	if len(files) == 0 {
		return errs.Invalid("at least one contribution file required")
	}
	w, err := observatory(*ws)
	if err != nil {
		return err
	}
	res, err := w.ImportFiles(files)
	if err != nil {
		return err
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
	if slices.Contains(res.Rejected, "incompatible") {
		return errs.Incompat("use contribution/1 y taxonomía 0.1")
	}
	if len(res.Rejected) > 0 {
		return errs.Invalid("aportaciones rechazadas")
	}
	return nil
}

func cmdReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	out := fs.String("out", "", "output file; if omitted, writes to reports/ with timestamp")
	format := fs.String("format", "json", "json|html")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" {
		return errs.Invalid("--workspace required")
	}
	w, err := observatory(*ws)
	if err != nil {
		return err
	}
	rep, err := w.BuildReport()
	if err != nil {
		return err
	}

	var data []byte
	switch *format {
	case "json":
		data, err = json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return errs.IO("marshal json", err)
		}
	case "html":
		data, err = report.RenderHTML(rep)
		if err != nil {
			return errs.IO("render html", err)
		}
	default:
		return errs.Invalid("unknown format ")
	}

	if *out == "" {
		ts := time.Now().UTC().Format("20060102T150405.000000000Z")
		ext := "json"
		if *format == "html" {
			ext = "html"
		}
		*out = filepath.Join(*ws, "reports", ts+"."+ext)
	}
	if err := files.Write(*out, data, false); err != nil {
		return errs.IO("write report", err)
	}
	fmt.Println("informe guardado")
	return nil
}

func cmdExclude(args []string) error {
	fs := flag.NewFlagSet("exclude", flag.ContinueOnError)
	ws := fs.String("workspace", "", "")
	id := fs.String("id", "", "")
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return errs.InvalidW("flags", err)
	}
	if *ws == "" || *id == "" {
		return errs.Invalid("--workspace and --id required")
	}
	if err := ids.Validate(*id); err != nil {
		return errs.InvalidW("id", err)
	}
	w, err := observatory(*ws)
	if err != nil {
		return err
	}
	if err := w.Exclude(*id); err != nil {
		return err
	}
	fmt.Printf("excluida: %s\n", *id)
	return nil
}

func observatory(dir string) (application.Observatory, error) {
	repo, e := aggregate.Open(dir)
	return application.Observatory{Store: repo, Input: aggregate.ReadContribution}, e
}
