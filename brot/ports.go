package brot

import "context"

// Ports de sortida del domini brot (arquitectura hexagonal) per als
// adaptadors de la PR 3. El domini els declara i mai no els crida.

// Empaquetador segella, obre, signa i verifica els blocs d'un brot o d'un
// delta dins un .9x per a un node destí (PR 1: ranures node_x25519 i
// signatura_ed25519 d'adapter/ninex).
type Empaquetador interface {
	// Segella xifra els blocs per al node destí (identificador de perímetre).
	Segella(ctx context.Context, blocs map[string][]byte, nodeDesti string) ([]byte, error)
	// Obre desxifra un .9x adreçat al node local.
	Obre(ctx context.Context, raw []byte, nodeLocal string) (map[string][]byte, error)
	// Signa afegeix la signatura d'origen del node o del propietari.
	Signa(ctx context.Context, raw []byte, nodeOrigen string) ([]byte, error)
	// Verifica comprova la signatura d'origen abans d'obrir.
	Verifica(ctx context.Context, raw []byte, nodeOrigen string) error
}

// BustiaBrots és la bústia personal xifrada d'extrem a extrem (carpeta
// sincronitzada, núvol propi o repo privat) on es deixen brots, deltes i
// ordres d'aturada global. Els nodes fan pull quan es desperten.
type BustiaBrots interface {
	PublicaBrot(ctx context.Context, nodeDesti string, raw []byte) error
	RecullBrots(ctx context.Context, nodeLocal string) ([][]byte, error)
	PublicaDelta(ctx context.Context, raw []byte) error
	RecullDeltas(ctx context.Context, nodeLocal string) ([][]byte, error)
	PublicaAturaTot(ctx context.Context, ordreSignada []byte) error
	RecullAturaTot(ctx context.Context, nodeLocal string) ([][]byte, error)
}
