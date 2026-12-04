package commands

import (
	"unicode"
	"unicode/utf8"
)

// Las teclas que tocás mientras dictás son correcciones dichas con la mano: la
// coma que no querés decir en voz alta, o la mayúscula que hace falta porque el
// dictado arranca una oración. No pasan por el motor de voz, así que no hay
// palabra que pueda confundirlas con texto.

// Mark es un signo que se tocó en el teclado mientras hablabas.
//
// After es cuántas palabras de lo que dictaste había escuchado el motor cuando
// tocaste la tecla, y el signo va justo después de esa palabra. Se cuentan
// palabras y no caracteres porque el texto en vivo y el final no coinciden letra
// por letra —el motor corrige tildes y mayúsculas al cerrar—, y en cantidad de
// palabras casi siempre sí.
//
// Cuando no hay palabras para contar —el motor no da texto en vivo, o todavía
// no llegó el primero— el lugar sale del reloj: Fraction es en qué parte de la
// grabación tocaste la tecla, de 0 a 1, y el signo va en esa misma proporción
// de las palabras del texto final. Timed dice que vale Fraction y no After.
type Mark struct {
	After    int
	Text     string // "," "." o " "
	Timed    bool
	Fraction float64
}

// place es después de qué palabra va el signo, en un texto de n palabras.
func (m Mark) place(n int) int {
	if !m.Timed {
		return m.After
	}
	f := m.Fraction
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return int(f*float64(n) + 0.5)
}

// Case es cómo arranca el dictado, según la flecha que hayas tocado.
type Case int

const (
	// CaseAsSpoken deja la primera letra como la escribió el motor.
	CaseAsSpoken Case = iota
	// CaseUpper es la flecha arriba: el dictado arranca una oración.
	CaseUpper
	// CaseLower es la flecha abajo: el dictado sigue una oración empezada.
	CaseLower
)

// Edits es todo lo que se tocó durante un dictado.
type Edits struct {
	Marks []Mark
	Case  Case
}

// Empty dice si no se tocó nada.
func (e Edits) Empty() bool { return len(e.Marks) == 0 && e.Case == CaseAsSpoken }

// markRule es cómo se pega cada signo: la coma y el punto contra la palabra de
// atrás, como sus comandos hablados. Van acá y no en la tabla de comandos a
// propósito: si apagaste el comando "coma" porque te molesta la palabra, la
// tecla tiene que seguir andando.
func markRule(text string) rule {
	switch text {
	case ",", ".":
		return closing(text)
	}
	return loose(text)
}

// SetCase pone la primera letra del plan en mayúscula o en minúscula.
//
// La primera letra es la primera que sea letra: en "¿cómo andás?" es la c, no
// el signo.
func (p *Plan) SetCase(c Case) {
	if c == CaseAsSpoken {
		return
	}
	for i := range p.Steps {
		if p.Steps[i].Key != "" {
			continue
		}
		text := p.Steps[i].Text
		for at, r := range text {
			if !unicode.IsLetter(r) {
				continue
			}
			changed := unicode.ToUpper(r)
			if c == CaseLower {
				changed = unicode.ToLower(r)
			}
			p.Steps[i].Text = text[:at] + string(changed) + text[at+utf8.RuneLen(r):]
			return
		}
	}
}

// space escribe el espacio de la barra: uno más de los que habría habido sin
// tocarla. Entre dos palabras quedan dos, que es lo que se ve cuando lo pedís;
// al principio queda uno, que separa el dictado de la palabra que ya estaba en
// el editor.
func (b *builder) space() {
	gap := len(b.steps) > 0 && !b.fresh && !b.tight
	b.writeText(" ")
	b.fresh = false
	// Si ya iba a haber un espacio, éste es el de más y la palabra siguiente
	// pone el suyo; si no, éste es el único y la siguiente va pegada.
	b.tight = !gap
}

// mark escribe un signo tocado en el teclado.
func (b *builder) mark(m Mark) {
	if m.Text == " " {
		b.space()
		return
	}
	b.apply(markRule(m.Text))
}
