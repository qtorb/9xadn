package contrasenyes

import "testing"

func TestLlista(t *testing.T) {
	l := Nova()
	if l.Mida() != 10000 {
		t.Fatalf("%d entrades", l.Mida())
	}
	for _, c := range []string{"password1234", "PASSWORD1234", "1qaz2wsx3edc"} {
		if !l.Comuna(c) {
			t.Errorf("%s no hi és", c)
		}
	}
	if l.Comuna("cavall bateria grapa correcte") {
		t.Error("una frase llarga a la llista")
	}
}
