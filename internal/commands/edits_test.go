package commands

import "testing"

func withMarks(said string, enabled bool, marks ...Mark) string {
	return CompileWith(said, Options{Enabled: enabled}, marks).Text()
}

func TestLaComaTocadaVaDespuésDeLaPalabraQueSeEstabaDiciendo(t *testing.T) {
	got := withMarks("hola qué tal", true, Mark{After: 1, Text: ","})
	if got != "hola, qué tal" {
		t.Errorf("quedó %q", got)
	}
}

func TestElPuntoTocadoAlFinalCierraElDictado(t *testing.T) {
	got := withMarks("listo el deploy", true, Mark{After: 3, Text: "."})
	if got != "listo el deploy." {
		t.Errorf("quedó %q", got)
	}
}

func TestUnSignoTocadoDespuésDeLaÚltimaPalabraNoSePierde(t *testing.T) {
	// El texto final puede traer menos palabras que el parcial: el signo va
	// al final igual.
	got := withMarks("listo", true, Mark{After: 7, Text: "."})
	if got != "listo." {
		t.Errorf("quedó %q", got)
	}
}

func TestLaTeclaAndaAunqueElComandoHabladoEstéApagado(t *testing.T) {
	got := withMarks("hola coma qué tal", false, Mark{After: 1, Text: ","})
	if got != "hola, coma qué tal" {
		t.Errorf("quedó %q", got)
	}
}

func TestUnSignoEnElMedioDeUnComandoVaDespuésDelComando(t *testing.T) {
	got := withMarks("hola punto y coma chau", true, Mark{After: 2, Text: ","})
	if got != "hola;, chau" {
		t.Errorf("quedó %q", got)
	}
}

func TestLosSignosSeOrdenanPorLugar(t *testing.T) {
	got := withMarks("uno dos tres", true,
		Mark{After: 2, Text: ","}, Mark{After: 1, Text: ","})
	if got != "uno, dos, tres" {
		t.Errorf("quedó %q", got)
	}
}

func TestElEspacioAlPrincipioSeparaDeLoQueYaEstaba(t *testing.T) {
	got := withMarks("mundo", true, Mark{After: 0, Text: " "})
	if got != " mundo" {
		t.Errorf("quedó %q", got)
	}
}

func TestElEspacioEnElMedioAgregaUnoMás(t *testing.T) {
	got := withMarks("hola mundo", true, Mark{After: 1, Text: " "})
	if got != "hola  mundo" {
		t.Errorf("quedó %q", got)
	}
}

func TestElEspacioAlFinalQuedaAlFinal(t *testing.T) {
	got := withMarks("hola", true, Mark{After: 1, Text: " "})
	if got != "hola " {
		t.Errorf("quedó %q", got)
	}
}

func TestSinPalabrasElSignoSaleSolo(t *testing.T) {
	got := withMarks("", true, Mark{After: 0, Text: ","})
	if got != "," {
		t.Errorf("quedó %q", got)
	}
}

func TestLaFlechaArribaPoneMayúsculaYLaDeAbajoMinúscula(t *testing.T) {
	cases := []struct {
		said string
		c    Case
		want string
	}{
		{"hola mundo", CaseUpper, "Hola mundo"},
		{"Hola mundo", CaseLower, "hola mundo"},
		{"Hola mundo", CaseAsSpoken, "Hola mundo"},
		{"abre pregunta cómo andás signo de pregunta", CaseUpper, "¿Cómo andás?"},
		{"él dijo", CaseUpper, "Él dijo"},
	}
	for _, c := range cases {
		plan := Compile(c.said, Options{Enabled: true})
		plan.SetCase(c.c)
		if got := plan.Text(); got != c.want {
			t.Errorf("%q con %d → %q, quería %q", c.said, c.c, got, c.want)
		}
	}
}

func TestLaMayúsculaSaltaLasTeclasDelPlan(t *testing.T) {
	plan := Compile("enter hola", Options{Enabled: true})
	plan.SetCase(CaseUpper)
	if got := plan.Text(); got != "\nHola" {
		t.Errorf("quedó %q", got)
	}
}

func TestSinPalabrasContadasElSignoVaEnLaProporciónDelReloj(t *testing.T) {
	cases := []struct {
		fraction float64
		want     string
	}{
		{0, ", uno dos tres cuatro"},
		{0.5, "uno dos, tres cuatro"},
		{0.95, "uno dos tres cuatro,"},
		{1.4, "uno dos tres cuatro,"},
	}
	for _, c := range cases {
		got := withMarks("uno dos tres cuatro", true, Mark{Timed: true, Fraction: c.fraction, Text: ","})
		if got != c.want {
			t.Errorf("en %.2f → %q, quería %q", c.fraction, got, c.want)
		}
	}
}

func TestElPuntoTocadoTambiénPideMayúscula(t *testing.T) {
	got := withMarks("listo mañana sigo", true, Mark{After: 1, Text: "."})
	if got != "listo. Mañana sigo" {
		t.Errorf("quedó %q", got)
	}
	got = withMarks("listo mañana sigo", false, Mark{After: 1, Text: "."})
	if got != "listo. Mañana sigo" {
		t.Errorf("con los comandos apagados quedó %q", got)
	}
}
