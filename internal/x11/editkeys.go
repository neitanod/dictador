package x11

import "sort"

// Las teclas de edición son las que corrigen el dictado mientras hablás: las
// flechas deciden si arranca con mayúscula, y la coma, el punto y el espacio se
// meten en el lugar donde ibas. Como las de idioma, se agarran mientras dura la
// grabación para que no le lleguen a la ventana de atrás.

// EditKey es lo que se tocó.
type EditKey int

const (
	EditUpper EditKey = iota + 1 // flecha arriba
	EditLower                    // flecha abajo
	EditComma
	EditPeriod
	EditSpace
)

// editKeyNames es qué keysym dispara cada edición.
var editKeyNames = []struct {
	name string
	key  EditKey
}{
	{"Up", EditUpper},
	{"Down", EditLower},
	{"comma", EditComma},
	{"period", EditPeriod},
	{"space", EditSpace},
}

// Text es el signo que escribe la tecla, o "" si es una flecha.
func (k EditKey) Text() string {
	switch k {
	case EditComma:
		return ","
	case EditPeriod:
		return "."
	case EditSpace:
		return " "
	}
	return ""
}

// resolveEditKeys arma el mapa keycode → edición. Una tecla que este teclado no
// tenga se saltea: las demás siguen andando.
func resolveEditKeys(k *Keymap) map[int]EditKey {
	codes := map[int]EditKey{}
	for _, e := range editKeyNames {
		found, err := resolve(k, e.name)
		if err != nil {
			continue
		}
		for code := range found {
			codes[code] = e.key
		}
	}
	return codes
}

// Edits es por donde salen las teclas de edición tocadas durante la grabación.
func (l *Listener) Edits() <-chan EditKey { return l.edits }

// GrabEditKeys se queda con las teclas de edición mientras dura la grabación.
// Recién desde acá una flecha o una coma cuentan como edición; antes son
// cualquier otra tecla, y en el umbral del arranque cancelan como siempre.
func (l *Listener) GrabEditKeys() error {
	l.mu.Lock()
	if l.editing {
		l.mu.Unlock()
		return nil
	}
	l.editing = true
	codes := make([]int, 0, len(l.editCodes))
	for code := range l.editCodes {
		codes = append(codes, code)
	}
	l.mu.Unlock()
	sort.Ints(codes)
	return l.conn.GrabKeys(codes)
}

// UngrabEditKeys devuelve las teclas de edición al resto del sistema.
func (l *Listener) UngrabEditKeys() {
	l.mu.Lock()
	if !l.editing {
		l.mu.Unlock()
		return
	}
	l.editing = false
	codes := make([]int, 0, len(l.editCodes))
	for code := range l.editCodes {
		codes = append(codes, code)
	}
	l.mu.Unlock()
	l.conn.UngrabKeys(codes)
}

// editKey dice si el keycode es una tecla de edición en juego ahora mismo.
func (l *Listener) editKey(code int) (EditKey, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.editing {
		return 0, false
	}
	key, ok := l.editCodes[code]
	return key, ok
}
