package daemon

import (
	"testing"

	"github.com/neitanod/dictador/internal/commands"
	"github.com/neitanod/dictador/internal/x11"
)

// La coma tocada mientras hablás se ve enseguida en la ventanita, en el lugar
// de la última palabra que había escuchado el motor.
func TestLaComaTocadaSeVeEnLaVentanita(t *testing.T) {
	d, ui, _, _ := daemonDePrueba(t, cfgTraducción())
	d.state = recording
	d.applyPartial("hola qué tal", d.generation)

	d.onEdit(x11.EditComma)
	if ui.text != "hola qué tal," {
		t.Errorf("la ventanita muestra %q", ui.text)
	}

	d.applyPartial("hola qué tal cómo andás", d.generation)
	if ui.text != "hola qué tal, cómo andás" {
		t.Errorf("con el parcial nuevo muestra %q", ui.text)
	}
}

func TestLaFlechaArribaSeVeEnLaVentanitaYGanaLaÚltima(t *testing.T) {
	d, ui, _, _ := daemonDePrueba(t, cfgTraducción())
	d.state = recording
	d.applyPartial("hola", d.generation)

	d.onEdit(x11.EditUpper)
	if ui.text != "Hola" {
		t.Errorf("con ↑ muestra %q", ui.text)
	}
	d.onEdit(x11.EditLower)
	if ui.text != "hola" {
		t.Errorf("con ↑ y después ↓ muestra %q", ui.text)
	}
}

func TestFueraDeLaGrabaciónLasTeclasNoHacenNada(t *testing.T) {
	d, _, _, _ := daemonDePrueba(t, cfgTraducción())
	d.state = idle
	d.onEdit(x11.EditComma)
	if !d.edits.Empty() {
		t.Errorf("quedó anotado %+v", d.edits)
	}
}

// Lo que se pega lleva las teclas puestas sobre el texto final.
func TestLoPegadoLlevaLasTeclas(t *testing.T) {
	d, _, _, puesto := daemonDePrueba(t, cfgTraducción())
	edits := commands.Edits{
		Case:  commands.CaseUpper,
		Marks: []commands.Mark{{After: 1, Text: ","}, {After: 3, Text: "."}},
	}
	d.deliver(result{text: "hola qué tal", edits: edits})
	if got := puesto.plan.Text(); got != "Hola, qué tal." {
		t.Errorf("se pegó %q", got)
	}
}

// En un dictado traducido la coma ya viajó en el texto que se tradujo; lo que
// queda por aplicar es la mayúscula, sobre el texto en inglés.
func TestLaTraducciónLlevaLaMayúscula(t *testing.T) {
	cfg := cfgTraducción()
	cfg.Translate.PreviewMs = 0
	d, _, _, puesto := daemonDePrueba(t, cfg)
	edits := commands.Edits{Case: commands.CaseLower}
	d.deliver(result{text: "Hello there", language: "en", edits: edits})
	if got := puesto.plan.Text(); got != "hello there" {
		t.Errorf("se pegó %q", got)
	}
}
