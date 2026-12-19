package explore

// Graph is the output port for the knowledge graph (06 §4). Adapters live in
// adapter/…; only package app calls it.
//
// Observe returns one complete Observation per requested QID (outgoing Edges
// and incoming In) and how many requests the call cost. A call with at most
// Rules.BatchMax QIDs must declare at most Rules.CallMax requests (one batched
// entity read plus one search for incoming links); the use case refuses a
// call it cannot pay for and treats a larger declaration as a port failure.
type Graph interface {
	Observe(qids []string) (obs []Observation, requests int, err error)
}

// ObserveError lets an adapter say which entity failed. Any other error is
// attributed to the first QID of the call.
type ObserveError struct {
	QID string
	Err error
}

func (e *ObserveError) Error() string { return e.QID + ": " + e.Err.Error() }
func (e *ObserveError) Unwrap() error { return e.Err }
