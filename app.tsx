import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { openDB, write, backup, restore, download } from "./storage";
declare function replay(raw: string, day: number): string;
declare class Go {
  importObject: WebAssembly.Imports;
  run(i: WebAssembly.Instance): Promise<void>;
}
type Life = {
  Version: number;
  Name: string;
  ID: string;
  DNA: number[];
  Interests: number[];
  Born: number;
  Events: { Card: number; Action: string; Day: number }[];
};
type State = {
  Week: number[];
  Reason: {
    Base: number;
    RepeatPenalty: number;
    Continuity: number;
    LastPenalty: number;
    Total: number;
    Ties: number;
  };
  Next: number;
  Remaining: number;
  Traits: number[];
  Affinity: number[];
  Changes: string[];
  Saved: boolean[];
};
const today = () => Math.floor(Date.now() / 86400000);
const parse = (raw: string): [Life, State] => JSON.parse(replay(raw, today()));
const topics = ["Natura", "Cosmos", "Ment"];
const traits = [
  "Curiositat",
  "Prudència",
  "Persistència",
  "Plasticitat",
  "Sociabilitat · latent",
  "Especialització",
  "Conservació",
  "Eficiència",
  "Autonomia",
];
const cards = [
  [
    "Un bosc connectat",
    "Els fongs formen xarxes que poden unir les arrels de diverses plantes.",
    "Les micorrizes intercanvien minerals i sucres amb les plantes. El transport entre arbres encara és objecte de debat.",
  ],
  [
    "Un dia més llarg que un any",
    "Venus triga més a girar sobre si mateix que a completar una òrbita.",
    "El gir respecte als estels dura 243 dies terrestres i l’òrbita uns 225. Entre dues sortides de sol passen uns 117 dies.",
  ],
  [
    "Recordar també és reconstruir",
    "Quan evoquem un record podem incorporar-hi informació nova.",
    "Prova de dibuixar de memòria una habitació i després compara els detalls amb la realitat.",
  ],
  [
    "Per què canvia el color de les fulles?",
    "En degradar-se la clorofil·la es fan visibles pigments grocs i taronges.",
    "Algunes espècies també produeixen antocianines vermelles a la tardor.",
  ],
  [
    "Mirar enrere en el temps",
    "La llum solar triga uns vuit minuts a arribar a la Terra.",
    "La distància mitjana és d’uns 150 milions de km. Divideix-la per 300.000 km per segon.",
  ],
  [
    "El punt cec",
    "En un punt de cada retina no hi ha receptors de llum.",
    "És per on surt el nervi òptic. El cervell completa part de la imatge amb informació del voltant.",
  ],
  [
    "Abelles que ballen",
    "La dansa de les abelles pot indicar on hi ha aliment.",
    "L’angle del tram de vibració respecte a la vertical representa una direcció respecte al Sol.",
  ],
  [
    "La Lluna també gira",
    "Veiem gairebé sempre la mateixa cara perquè el gir i l’òrbita estan sincronitzats.",
    "Camina al voltant d’una cadira mirant-la sempre. Quan tornis a l’inici hauràs fet un gir complet.",
  ],
  [
    "Aprendre amb pauses",
    "Separar les sessions d’estudi pot millorar el record a llarg termini.",
    "Demà intenta explicar una descoberta abans de tornar-la a llegir.",
  ],
  [
    "La pell dels pops",
    "Els pops poden canviar el patró de la pell en una fracció de segon.",
    "Petits músculs eixamplen sacs de pigment anomenats cromatòfors.",
  ],
  [
    "El cel fosc de la Lluna",
    "Fins i tot de dia, el cel lunar sembla negre.",
    "La seva atmosfera és massa tènue per dispersar la llum com passa a la Terra.",
  ],
  [
    "Quan dues tasques competeixen",
    "Alternar entre tasques pot afegir temps a cada canvi.",
    "Compara escriure dues sèries de lletres i nombres per separat amb escriure-les alternades.",
  ],
];
function Shape({ dna, seed }: { dna: number[]; seed: number }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const ctx = ref.current!.getContext("2d")!;
    let frame = 0;
    function paint(ms: number) {
      const t = ms / 4000;
      ctx.clearRect(0, 0, 600, 600);
      for (let j = 0; j < 68; j++) {
        const z = (j / 68) * Math.PI;
        ctx.beginPath();
        for (let n = 0; n <= 200; n++) {
          const a = (n * Math.PI) / 100,
            r =
              (180 +
                36 * Math.sin(a * (3 + (seed % 5)) + z + t) +
                dna[0] * 0.37 * Math.cos(3 * a - t + z * 2)) *
              Math.sin(z);
          ctx.lineTo(
            300 + r * Math.cos(a),
            300 + r * Math.sin(a) * 0.84 + 80 * Math.cos(z),
          );
        }
        ctx.strokeStyle =
          "hsla(" + ((seed + dna[5] * 2 + j) % 360) + ",90%,76%,.58)";
        ctx.lineWidth = 1.6;
        ctx.stroke();
      }
    }
    paint(0);
    function loop(t: number) {
      paint(t);
      frame = requestAnimationFrame(loop);
    }
    if (!matchMedia("(prefers-reduced-motion: reduce)").matches)
      frame = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(frame);
  }, [dna, seed]);
  return (
    <canvas
      aria-label="Forma de l’individu"
      width="600"
      height="600"
      ref={ref}
    />
  );
}
function App({ initial }: { initial?: string }) {
  const [enabled, enable] = useState(localStorage.getItem("metrics") === "yes");
  const consent = (
    <label>
      <input
        type="checkbox"
        checked={enabled}
        onChange={(e) => {
          if (e.target.checked) localStorage.setItem("metrics", "yes");
          else localStorage.removeItem("metrics");
          enable(e.target.checked);
        }}
      />
      Calcula mètriques locals del diari complet. Sense enviaments.
    </label>
  );
  const [raw, set] = useState(initial),
    [page, go] = useState(0),
    [msg, say] = useState(""),
    [name, N] = useState(""),
    [dna, D] = useState([80, 65, 75, 70, 45, 55, 60, 70, 40]),
    [interest, I] = useState([70, 50, 45]),
    [pass, P] = useState(""),
    [day, tick] = useState(today);
  useEffect(() => {
    const timer = setInterval(() => tick(today()), 30000);
    return () => clearInterval(timer);
  }, []);
  const pair = raw ? parse(raw) : undefined,
    l = pair?.[0],
    s = pair?.[1],
    idx = s?.Next ?? 0;
  function navigate(n: number) {
    go(n);
    say("");
    P("");
    window.scrollTo(0, 0);
  }
  async function commit(value?: Life, n = 0) {
    try {
      const next = value ? JSON.stringify(value) : undefined;
      if (next) parse(next);
      await write(raw, next);
      if (!next) {
        localStorage.removeItem("metrics");
        enable(false);
        D([80, 65, 75, 70, 45, 55, 60, 70, 40]);
        I([70, 50, 45]);
      }
      set(next);
      navigate(n);
    } catch {
      say(
        "No s’ha desat. Revisa els límits, l’espai i si hi ha una altra pestanya activa.",
      );
    }
  }
  const sliders = (
    values: number[],
    names: string[],
    change: (v: number[]) => void,
  ) =>
    names.map((label, i) => (
      <label key={label}>
        {label} {values[i]}
        <input
          type="range"
          min="0"
          max="100"
          value={values[i]}
          onChange={(e) =>
            change(values.map((v, j) => (i === j ? +e.target.value : v)))
          }
        />
      </label>
    ));
  const portability = (
    <details>
      <summary>Còpia i restauració</summary>
      <p>
        Tria una frase de 12 caràcters o més. Sense ella no podràs recuperar la
        còpia.
      </p>
      <input
        type="password"
        placeholder="Frase de pas"
        value={pass}
        onChange={(e) => P(e.target.value)}
      />
      {raw && (
        <button
          disabled={pass.length < 12}
          onClick={() =>
            backup(pass, raw)
              .then(() => P(""))
              .catch(() => say("Error de xifrat"))
          }
        >
          Exporta còpia xifrada
        </button>
      )}
      <p>Restaura un fitxer .9x</p>
      <input
        type="file"
        disabled={pass.length < 12}
        onChange={async (e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          if (!file) return;
          try {
            const [life] = parse(await restore(pass, file));
            if (
              confirm("Restaura " + life.Name + "? Substituirà l’estat local.")
            )
              await commit(life);
          } catch {
            say("Còpia o frase incorrecta. Comprova també la data.");
          }
        }}
      />
    </details>
  );
  const events = l?.Events ?? [],
    metrics =
      enabled && l && s
        ? {
            retorn: [1, 7, 30].map((n) =>
              day - l.Born < n
                ? null
                : events.some((e) => e.Day === l.Born + n),
            ),
            variacio: s.Traits.map((v, i) => v - l.DNA[i]),
            positives: events.filter((e) =>
              ["Guarda", "Aprofundeix", "Explora"].includes(e.Action),
            ).length,
            interaccions: events.length,
            descartades: events.filter((e) => e.Action === "Descarta").length,
            temes: new Set(events.map((e) => e.Card % 3)).size,
            dies: new Set(events.map((e) => e.Day)).size,
          }
        : null;
  const last = events.at(-1);
  const why = s?.Reason;
  const topic = idx % 3;
  const card = (
    <>
      <small>
        {topics[idx % 3]} · {s?.Remaining} accions disponibles avui
      </small>
      <h2>{cards[idx][0]}</h2>
      <p>{cards[idx][1]}</p>
      {why && s && (
        <details key={idx}>
          <summary>Per què aquesta descoberta?</summary>
          <p>
            La teva afinitat amb {topics[topic]} és de {s.Affinity[topic]} sobre
            100.
            {why.Continuity > 0 &&
              " La persistència afavoreix continuar amb el tema anterior."}
            {last?.Action === "Canvia" &&
              last.Card % 3 !== topic &&
              " Has demanat un canvi i he donat menys pes al tema anterior."}
            {!events.some((e) => e.Card === idx) &&
              " Encara no has triat cap acció per a aquesta fitxa."}
          </p>
          <div className="score">
            <div className="row">
              Afinitat i especialització <b>{why.Base}</b>
            </div>
            {!!why.Continuity && (
              <div className="row">
                Continuïtat{" "}
                <b>
                  {why.Continuity > 0 ? "+" : ""}
                  {why.Continuity}
                </b>
              </div>
            )}
            {!!why.RepeatPenalty && (
              <div className="row">
                Repeticions <b>−{why.RepeatPenalty}</b>
              </div>
            )}
            {!!why.LastPenalty && (
              <div className="row">
                Última fitxa <b>−{why.LastPenalty}</b>
              </div>
            )}
            <hr />
            <div className="row">
              Puntuació guanyadora <b>{why.Total}</b>
            </div>
          </div>
          {why.Ties > 1 && (
            <p>
              Hi ha {why.Ties} fitxes empatades. Cada dia canvia l’ordre de
              desempat.
            </p>
          )}
        </details>
      )}
    </>
  );
  return (
    <>
      <header>
        ✳ 9xadn <small>LOCAL · SENSE IA</small>
      </header>
      {l && (
        <nav>
          {["Individu", "Explora", "Memòria", "Evolució", "Opcions"].map(
            (v, i) => (
              <button
                key={v}
                aria-pressed={page === i}
                onClick={() => navigate(i)}
              >
                {v}
              </button>
            ),
          )}
        </nav>
      )}
      <output role="alert">{msg}</output>
      <div className="grid">
        <article>
          <Shape
            dna={s?.Traits ?? dna}
            seed={l ? parseInt(l.ID.slice(0, 4), 16) + events.length : 95}
          />
          <small>
            {l
              ? "DIA " +
                (day - l.Born + 1) +
                " · " +
                events.length +
                " EXPERIÈNCIES"
              : "01 / NAIXEMENT"}
          </small>
          <h1>{l?.Name ?? "Tot comença aquí."}</h1>
        </article>
        <section>
          {!l || !s ? (
            <>
              <h2>Crea el teu individu</h2>
              <p>
                Poseu a prova la vostra curiositat amb una descoberta cada dia.
                Tot queda en aquest navegador.
              </p>
              <input
                placeholder="Nom de l’individu"
                maxLength={24}
                value={name}
                onChange={(e) => N(e.target.value)}
              />
              <h3>Què t’interessa?</h3>
              {sliders(interest, topics, I)}
              {consent}
              <details>
                <summary>Personalitza l’ADN i la iniciativa</summary>
                {sliders(dna, traits, D)}
                <button
                  onClick={() =>
                    D(dna.map(() => Math.floor(Math.random() * 101)))
                  }
                >
                  ADN aleatori
                </button>
              </details>
              <button
                className="primary"
                disabled={!name.trim()}
                onClick={() =>
                  commit({
                    Version: 1,
                    ID: crypto.randomUUID(),
                    Born: today(),
                    Name: name.trim(),
                    DNA: dna,
                    Interests: interest,
                    Events: [],
                  })
                }
              >
                Dona-li vida
              </button>
              {portability}
            </>
          ) : page === 0 ? (
            <>
              {s.Traits[8] > 0 ? card : <h2>Quan vulguis, comencem.</h2>}
              <button className="primary" onClick={() => navigate(1)}>
                Veure descoberta
              </button>
              <p>
                Les teves decisions ajusten les propostes. Pots consultar cada
                canvi a Memòria.
              </p>
            </>
          ) : page === 1 ? (
            <>
              {last && (
                <p role="status">
                  Última tria · {last.Action} · {topics[last.Card % 3]}{" "}
                  {s.Changes[events.length - 1]}
                </p>
              )}
              {card}
              <details key={idx}>
                <summary>En vull saber més</summary>
                <p>{cards[idx][2]}</p>
              </details>
              <p>
                Què fem? Cada tria queda al diari i dona pas a una altra
                proposta.
              </p>
              <div className="row">
                {["Explora", "Aprofundeix", "Guarda", "Descarta", "Canvia"].map(
                  (a) => (
                    <button
                      key={a}
                      disabled={!s.Remaining}
                      onClick={() =>
                        commit(
                          {
                            ...l,
                            Events: [
                              ...events,
                              { Card: idx, Day: today(), Action: a },
                            ],
                          },
                          a === "Aprofundeix" ? 2 : 1,
                        )
                      }
                    >
                      {a}
                    </button>
                  ),
                )}
              </div>
              {!s.Remaining && <p>Torna demà o revisa els records.</p>}
            </>
          ) : page === 2 ? (
            <>
              <h2>Memòria</h2>
              {!events.length && "Encara no hi ha records."}
              {s.Saved.some(Boolean) && (
                <details>
                  <summary>Descobertes guardades</summary>
                  {cards.map(
                    ([title, text], i) =>
                      s.Saved[i] && (
                        <p key={title}>
                          <strong>{title}</strong> · {text}
                        </p>
                      ),
                  )}
                </details>
              )}
              {events
                .map((e, i) => (
                  <div key={i}>
                    <hr />
                    <small>
                      Dia {e.Day - l.Born + 1} · {e.Action}
                    </small>
                    <h3>{cards[e.Card][0]}</h3>
                    {["Guarda", "Aprofundeix", "Explora"].includes(
                      e.Action,
                    ) && <p>{cards[e.Card][2]}</p>}
                    {topics[e.Card % 3]} · {s.Changes[i]}
                  </div>
                ))
                .reverse()}
            </>
          ) : page === 3 ? (
            <>
              <h2>Evolució</h2>
              <h3>Últims 7 dies</h3>
              <p>
                Decisions per tema, inclosos els canvis i els descartaments.
              </p>
              {topics.map((topic, i) => (
                <div className="row" key={topic}>
                  {topic}
                  <meter
                    aria-label={topic}
                    min={0}
                    max={Math.max(1, ...s.Week)}
                    value={s.Week[i]}
                  />
                  <b>{s.Week[i]}</b>
                </div>
              ))}
              <hr />
              <p>Naixement → avui</p>
              {[...traits, ...topics].map((v, i) => (
                <p key={v} className="row">
                  {v}
                  <strong>
                    {[...l.DNA, ...l.Interests][i]} →{" "}
                    {[...s.Traits, ...s.Affinity][i]}
                  </strong>
                </p>
              ))}
            </>
          ) : (
            <>
              <h2>Opcions</h2>
              <p>{l.ID}</p>
              <p>
                Historial local sense xifrar. Cap enviament automàtic. Si
                esborres les dades del navegador perdràs l’individu.
              </p>
              {portability}
              {consent}
              {metrics && (
                <details>
                  <summary>Mètriques locals</summary>
                  <p>{JSON.stringify(metrics)}</p>
                  <button
                    onClick={() =>
                      download(
                        new Blob([JSON.stringify(metrics)]),
                        "metriques.json",
                      )
                    }
                  >
                    Descarrega el resum
                  </button>
                </details>
              )}
              <button
                onClick={() => {
                  if (
                    confirm("Esborra definitivament aquest individu local?")
                  ) {
                    N("");
                    commit();
                  }
                }}
              >
                Esborra l’individu
              </button>
            </>
          )}
        </section>
      </div>
    </>
  );
}
async function start() {
  const go = new Go();
  const wasm = await WebAssembly.instantiate(
    await (await fetch("core.wasm")).arrayBuffer(),
    go.importObject,
  );
  void go.run(wasm.instance);
  const initial = await openDB();
  if (initial) parse(initial);
  createRoot(document.querySelector("main")!).render(<App initial={initial} />);
  if ("serviceWorker" in navigator)
    await navigator.serviceWorker.register("./sw.js");
}
start().catch(() => {
  document.querySelector("main")!.textContent =
    "No s’ha pogut obrir el nucli local. Comprova la data, el navegador i l’emmagatzematge.";
});
