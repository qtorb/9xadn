package perimetre

import "context"

// Ports de sortida del domini perimetre (arquitectura hexagonal).
// Els adaptadors viuen a adapter/…; el domini els declara i mai no els crida.

// NotificadorAprovacio envia una sol·licitud d'aprovació remota al propietari
// (estil Latte: notificació mòbil, Telegram o app local) perquè aprovi,
// denegui o premi l'aturada d'emergència.
type NotificadorAprovacio interface {
	Notifica(ctx context.Context, s SolicitudAprovacio) error
}

// MagatzemEstat desa i carrega l'estat verificable de la colònia personal
// (per exemple dins del contenidor xifrat .9x o un fitxer local).
type MagatzemEstat interface {
	Carrega(ctx context.Context, propietari string) (*EstatColonia, error)
	Desa(ctx context.Context, estat *EstatColonia) error
}
