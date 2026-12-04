package x11

import (
	"time"

	"github.com/jezek/xgb/xproto"
)

// Pegar en X es copiar y mandar Ctrl+V: no hay otra forma de meter un texto
// largo, con tildes y en cualquier app, que no pase por el portapapeles. Cuando
// el usuario no quiere que el dictado le pise lo que tenía copiado, el
// portapapeles se presta: se lee lo que había, se pega, y cuando la app de
// enfrente ya se llevó el texto se le devuelve lo de antes.

// Snapshot es lo que había en el portapapeles antes de dictar.
type Snapshot struct {
	// Text es lo copiado, si era texto.
	Text string
	// Empty dice que no había nada copiado: devolver es soltar la selección.
	Empty bool
	// Readable dice si se pudo leer. Una imagen, o un texto tan grande que
	// viaja en partes, no se puede guardar, y entonces no hay cómo devolverlo.
	Readable bool

	served uint64
}

// Snapshot lee lo que hay en el portapapeles ahora.
func (cb *Clipboard) Snapshot() Snapshot {
	cb.mu.RLock()
	served := cb.served
	cb.mu.RUnlock()

	reply, err := xproto.GetSelectionOwner(cb.conn.X, cb.clipboard).Reply()
	if err != nil {
		return Snapshot{served: served}
	}
	switch reply.Owner {
	case xproto.WindowNone:
		return Snapshot{Empty: true, Readable: true, served: served}
	case cb.window:
		// Lo copiamos nosotros —un dictado anterior, o lo que devolvimos la
		// vez pasada—: se lee de memoria, sin ir hasta el servidor.
		return Snapshot{Text: cb.Text(), Readable: true, served: served}
	}

	text, ok := cb.read()
	return Snapshot{Text: text, Readable: ok, served: served}
}

// read le pide el texto al dueño actual del portapapeles.
func (cb *Clipboard) read() (string, bool) {
	for {
		select {
		case <-cb.notify:
			continue
		default:
		}
		break
	}
	err := xproto.ConvertSelectionChecked(cb.conn.X, cb.window, cb.clipboard,
		cb.utf8, cb.selProp, xproto.TimeCurrentTime).Check()
	if err != nil {
		return "", false
	}
	var ev xproto.SelectionNotifyEvent
	select {
	case ev = <-cb.notify:
	case <-time.After(400 * time.Millisecond):
		return "", false
	}
	// Property 0 es el dueño diciendo que no tiene texto: lo copiado es una
	// imagen, un archivo, algo que no se puede guardar como string.
	if ev.Property == xproto.AtomNone {
		return "", false
	}
	const maxWords = 4 << 20 // 16 MB, en unidades de 4 bytes
	prop, err := xproto.GetProperty(cb.conn.X, true, cb.window, cb.selProp,
		xproto.GetPropertyTypeAny, 0, maxWords).Reply()
	if err != nil || prop.Type == cb.incr || prop.BytesAfter > 0 {
		return "", false
	}
	return string(prop.Value), true
}

// GiveBack devuelve lo que había en el portapapeles cuando la app de enfrente
// ya se llevó el texto pegado.
//
// El Ctrl+V es asincrónico: la app recibe la tecla y recién después le pide el
// contenido al dueño. Devolver antes haría que pegue lo de antes en vez del
// dictado. Por eso se espera el primer pedido, y después un rato sin pedidos
// nuevos, porque un plan con varios tramos pega varias veces. Si la app nunca
// pide nada —no aceptaba texto— se devuelve igual al vencer el plazo.
//
// Se devuelve sólo si el portapapeles sigue siendo el del pegado: si mientras
// tanto arrancó otro dictado o el usuario copió algo, eso es lo que vale.
func (cb *Clipboard) GiveBack(s Snapshot) {
	if !s.Readable {
		return
	}
	cb.mu.RLock()
	sets := cb.sets
	cb.mu.RUnlock()

	const (
		firstWait = 1500 * time.Millisecond
		quiet     = 250 * time.Millisecond
		step      = 20 * time.Millisecond
	)
	deadline := time.Now().Add(firstWait)
	lastServed, lastChange := s.served, time.Now()
	for time.Now().Before(deadline) {
		time.Sleep(step)
		cb.mu.RLock()
		served := cb.served
		cb.mu.RUnlock()
		if served != lastServed {
			lastServed, lastChange = served, time.Now()
			continue
		}
		if lastServed != s.served && time.Since(lastChange) >= quiet {
			break
		}
	}

	cb.mu.RLock()
	stale := cb.sets != sets
	cb.mu.RUnlock()
	if stale || !cb.Owns() {
		return
	}
	if s.Empty {
		_ = xproto.SetSelectionOwnerChecked(cb.conn.X, xproto.WindowNone,
			cb.clipboard, cb.serverTime()).Check()
		return
	}
	_ = cb.SetClipboard(s.Text)
}

func (cb *Clipboard) markServed() {
	cb.mu.Lock()
	cb.served++
	cb.mu.Unlock()
}
