package x11

import (
	"os"
	"testing"
	"time"
)

// Estas pruebas hablan con un servidor X de verdad y le tocan el portapapeles,
// así que corren sólo cuando se pide, sobre un display virtual:
//
//	xvfb-run -a -s -noreset env DICTADOR_XTEST=1 go test -run Prestado ./internal/x11/
//
// Contra el display de la sesión le pisarían el portapapeles al que programa.
func clipboards(t *testing.T, n int) []*Clipboard {
	t.Helper()
	if os.Getenv("DICTADOR_XTEST") == "" {
		t.Skip("prueba contra X: correla con xvfb-run y DICTADOR_XTEST=1")
	}
	out := make([]*Clipboard, n)
	for i := range out {
		cb, err := NewClipboard()
		if err != nil {
			t.Fatalf("no pude abrir X: %v", err)
		}
		t.Cleanup(cb.Close)
		out[i] = cb
	}
	return out
}

// otra app tiene algo copiado, el dictado se pega, y después el portapapeles
// vuelve a tener lo de la otra app.
func TestElPortapapelesPrestadoVuelveALoQueHabía(t *testing.T) {
	cbs := clipboards(t, 3)
	otraApp, dictador, editor := cbs[0], cbs[1], cbs[2]

	if err := otraApp.Set("lo que tenías copiado"); err != nil {
		t.Fatal(err)
	}
	antes := dictador.Snapshot()
	if !antes.Readable || antes.Text != "lo que tenías copiado" {
		t.Fatalf("leí %+v", antes)
	}
	if err := dictador.SetClipboard("el dictado"); err != nil {
		t.Fatal(err)
	}
	// El editor pega: le pide el texto al dueño.
	if pegado := editor.Snapshot(); pegado.Text != "el dictado" {
		t.Fatalf("el editor pegó %q", pegado.Text)
	}

	start := time.Now()
	dictador.GiveBack(antes)
	if time.Since(start) > time.Second {
		t.Errorf("devolver tardó %v: no vio el pegado y esperó el plazo entero", time.Since(start))
	}
	if después := editor.Snapshot(); después.Text != "lo que tenías copiado" {
		t.Errorf("después de devolver hay %q", después.Text)
	}
}

func TestSiNoHabíaNadaCopiadoQuedaVacío(t *testing.T) {
	cbs := clipboards(t, 2)
	dictador, editor := cbs[0], cbs[1]

	antes := dictador.Snapshot()
	if !antes.Empty {
		t.Skip("el display ya tenía algo copiado")
	}
	if err := dictador.SetClipboard("el dictado"); err != nil {
		t.Fatal(err)
	}
	editor.Snapshot()
	dictador.GiveBack(antes)
	if después := editor.Snapshot(); !después.Empty {
		t.Errorf("quedó %+v", después)
	}
}

// Si mientras se esperaba el pegado arrancó otra copia, lo de antes ya no
// vale: no se devuelve encima.
func TestNoSeDevuelveEncimaDeUnaCopiaNueva(t *testing.T) {
	cbs := clipboards(t, 2)
	dictador, editor := cbs[0], cbs[1]

	antes := Snapshot{Text: "viejo", Readable: true}
	if err := dictador.SetClipboard("el dictado"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { dictador.GiveBack(antes); close(done) }()
	time.Sleep(50 * time.Millisecond)
	if err := dictador.SetClipboard("el dictado siguiente"); err != nil {
		t.Fatal(err)
	}
	<-done
	if después := editor.Snapshot(); después.Text != "el dictado siguiente" {
		t.Errorf("quedó %q", después.Text)
	}
}
