[English](README.md) · **Español**

# dictador

Dictado por voz global para Linux/X11, en Go. Mantené una tecla, hablá, soltala,
y el texto aparece donde tenías el cursor. Y si mientras hablabas tocaste la
`e`, aparece en inglés.

Es la reimplementación en Go de [dictado](https://github.com/neitanod/dictado),
que está en Python y anda. Lo que cambia acá: un binario sin venv, sin toolkit
gráfico y sin `xdotool`, `xclip` ni `xprop` —X11 se habla directo—, y un daemon
que es una máquina de estados con canales en vez de señales de Qt y tres
temporizadores.

![El overlay mientras dictás](docs/overlay-parcial.png)

## Instalación

Hace falta Go 1.21 o más nuevo, y `parec` (paquete `pulseaudio-utils`), que ya
viene en cualquier Ubuntu con PipeWire.

```bash
git clone https://github.com/neitanod/dictador
cd dictador
make install          # compila y deja el binario en ~/.local/bin
dictador doctor       # chequea que todo esté en su lugar
```

Si además vas a tocar el código, `make link` deja en `~/.local/bin` un enlace a
`bin/dictador` en vez de una copia: desde ahí cada `make build` es lo que corre
la terminal, sin acordarse de reinstalar. `make install` avisa si estás pisando
un enlace con una copia, y `make link` avisa al revés.

`make install` no toca nada del sistema: compila y copia. Para tenerlo a un doble
click, `dictador desktop install` deja el ícono en el escritorio y la entrada en
el menú; para que arranque solo en cada login, `dictador service install`. Las
dos cosas también están abajo de todo en la página de configuración.

### El ícono del escritorio

El dictado corre sin ventana —no se ve nada hasta que apretás la tecla—, y eso
deja al que lo instala sin ninguna manera de prenderlo que no sea la terminal.
`dictador desktop install` la saca del medio: escribe el mismo `.desktop` de
freedesktop.org en el escritorio y en el menú, con el ícono propio, y hace
además lo que cada escritorio pide para tratarlo como un lanzador y no como un
archivo de texto: el bit de ejecución en todos, y en GNOME, Cinnamon y MATE la
marca de confianza que si no muestra "lanzador no confiable".

La carpeta del escritorio la busca donde el sistema la declara —`XDG_DESKTOP_DIR`,
`user-dirs.dirs`, `xdg-user-dir`— antes de adivinar: en una sesión en castellano
se llama Escritorio, y un ícono en `~/Desktop` es un ícono que nadie ve.

Copiar el ícono no alcanza para que se vea. Plasma arma la lista de carpetas de
íconos cuando arranca la sesión, y `~/.local/share/icons/hicolor/scalable/apps`
recién existe cuando alguien instala el primero ahí: si eso pasa con la sesión
abierta —que es justo lo que hace este botón— el lanzador queda con la hoja de
papel del ícono desconocido hasta el próximo login, con el archivo puesto y el
nombre resolviendo bien para cualquier programa que arranque después. El síntoma
es desconcertante: el ícono se ve en las Propiedades del atajo y no se ve en el
atajo. Por eso, después de copiarlo, el dictador emite la señal de D-Bus que las
aplicaciones Qt escuchan para rehacer esa lista. Donde nadie la escucha, no pasa
nada.

Como el lanzador invita a hacerle doble click de nuevo cuando no ves ninguna
ventana, hay un candado: el segundo `dictador run` se va sin tocar nada en vez
de ponerse a dictar en paralelo con el primero —los dos escuchan la tecla y el
texto saldría duplicado—. Y lanzado desde el ícono avisa por notificación que
arrancó, que es la única señal de vida que puede dar un programa que a propósito
no se ve por ningún lado.

## Uso

```bash
dictador run          # arranca el daemon y se queda escuchando la tecla
dictador shutdown     # y lo para
```

Con el daemon corriendo, mantené **AltGr + Control derecho**, hablá, y soltá. El
texto se pega donde estaba el cursor.

Pararlo desde la terminal que lo arrancó es un Ctrl+C, y esa terminal es
justamente la que no existe cuando lo prendiste con el ícono: para eso está
`dictador shutdown`, que busca al que tiene el candado, le pide que se vaya y
espera a que se haya ido de verdad. Si no había ninguno andando lo dice y sale
bien, así que un script puede llamarlo antes de arrancar el suyo sin averiguar
nada primero.

### Elegir otra combinación

```bash
dictador keys control                       # ver qué teclas hay
dictador config set hotkey.key "Menu"       # y elegir la tuya
```

Vale un nombre solo (`"Pause"`) o una combinación (`"AltGr+Control_R"`): lo
último es la tecla que dispara y lo de antes tiene que estar apretado. El orden
al apretar da igual. Hay aliases para las que nadie quiere buscar en `xmodmap`:
`AltGr`, `Ctrl`, `Alt`, `Shift`, `Super`, `RightCtrl`, `LeftCtrl`, `Menu`.

### Que las teclas sigan siendo teclas

La tecla del dictado no se agarra: se escucha por XInput2 en crudo, así que
sigue funcionando para el resto del sistema. Y para que un Control derecho de
verdad no dispare un dictado, hay un umbral: recién a los 180 ms de mantenerla
se empieza a grabar. Si mientras tanto apretás cualquier otra tecla, se cancela.

```bash
dictador config set hotkey.hold_threshold_ms 250
dictador config set hotkey.cancel_on_other_key false
```

### Qué pasa cuando soltás

| `action.on_release` | qué hace |
|---|---|
| `paste` | copia y pega en la ventana donde estabas (default) |
| `type` | teclea el texto, letra por letra |
| `clipboard` | lo deja en el portapapeles y nada más |
| `keep_open` | lo copia y deja la ventanita abierta para que lo leas |

Pegar es copiar y mandar `Ctrl+V`, así que de fábrica el dictado queda además
en el portapapeles. Si preferís que no te pise lo que tenías copiado, destildá
*Dejar el dictado en el portapapeles* en la configuración, o:

```bash
dictador config set action.keep_in_clipboard false
```

Ahí el portapapeles se presta: el dictador guarda lo que había, pega, y cuando
la ventana ya se llevó el texto le devuelve lo de antes. Si lo que tenías
copiado no es texto —una imagen, por ejemplo— no hay cómo guardarlo, y entonces
el dictado se teclea letra por letra en vez de pegarse, para no perderlo.
`PRIMARY`, lo que pega el botón del medio, queda como estaba.

En las terminales pega con `Ctrl+Shift+V`, que es lo que ahí funciona: se las
reconoce por su `WM_CLASS`. Si tenés una que la lista de fábrica no conoce,
`dictador window` te dice su clase, parado en esa ventana, y se la sumás:

```bash
dictador config set action.terminal_classes '[mi-terminal]'
```

### Modo toggle

Si preferís apretar una vez para arrancar y otra para cortar:

```bash
dictador config set hotkey.mode toggle
```

### Dónde aparece la ventanita

Por default sale abajo al centro de la pantalla donde está el mouse, que es
donde estás mirando. Se elige en la configuración, o desde la terminal:

```bash
dictador config set overlay.screen focus          # donde está la ventana que usás
dictador config set overlay.position top-right    # y arriba a la derecha de esa
```

| `overlay.screen` | dónde |
|---|---|
| `mouse` | la pantalla donde está el puntero (default) |
| `focus` | la pantalla donde está la ventana que estás usando |
| `primary` | siempre la principal |
| `all` | en todas a la vez |
| `HDMI-1`, `eDP-1`… | siempre en esa, por su nombre de salida |

`overlay.position` acepta las cuatro esquinas —`top-left`, `top-right`,
`bottom-left`, `bottom-right`—, los dos centrados —`top-center`,
`bottom-center`— y `center`.

`dictador doctor` te lista las pantallas conectadas y te dice en cuál va a
aparecer ahora mismo.

El tamaño de la letra va en `overlay.font_size`, en **puntos**, como en
cualquier programa: se rasteriza al DPI que declara tu pantalla, así que 19
puntos acá se ven igual de grandes que 19 puntos en el resto del escritorio.

```bash
dictador config set overlay.font_size 22
```

## Puntuación y comandos hablados

Hay cosas que no se dictan: se escriben. Decir "abre pregunta cómo andás signo
de pregunta" tiene que terminar en `¿cómo andás?`, y decir "entre corchetes"
tiene que dejar el cursor **entre** los dos corchetes, listo para lo que venga.

```
abre pregunta cómo va lo del deploy signo de pregunta punto y aparte
   → ¿cómo va lo del deploy?
     (y el cursor en la línea de abajo)

el archivo está en config barra dictador barra config punto toml
   → el archivo está en config/dictador/config.toml
```

**La ventanita ya los muestra aplicados mientras hablás**: cuando decís "abre
pregunta" ahí aparece el `¿`, y cuando decís "punto y aparte" el texto baja de
renglón. Lo que leés es lo que se va a escribir.

`dictador commands` los lista todos, y `--try` los prueba sin hablarle al
micrófono:

```bash
dictador commands
dictador commands --try "entre corchetes nota barra dos"
```

| lo que decís | lo que pasa |
|---|---|
| `punto y aparte` | `.` y salta a la línea siguiente |
| `punto y seguido` · `punto final` | `.` |
| `coma` | `,` |
| `punto y coma` | `;` |
| `abre pregunta` · `signo de pregunta` | `¿` · `?` |
| `abre admiración` · `signo de admiración` | `¡` · `!` |
| `entre corchetes` · `entre paréntesis` · `entre comillas` | escribe el par y deja el cursor adentro |
| `enter` · `tab` | la tecla de verdad, no el carácter |
| `guión` · `guión bajo` · `barra` · `barra invertida` | `-` · `_` · `/` · `\` |
| `signo pesos` · `numeral` · `hashtag` · `asterisco` | `$` · `#` · `#` · `*` |
| `signo más` · `signo igual` · `signo mayor` · `signo menor` · `ampersand` | `+` · `=` · `>` · `<` · `&` |
| `espacio espacio` | dos espacios, que en Markdown es un salto de línea |
| `borrar palabra` | borra la última palabra dictada |
| `borrá eso` | borra todo lo que venías dictando |

Los espacios se acomodan solos: la coma se pega a la palabra de atrás, el `¿` a
la de adelante, y la barra a las dos, que es lo que hace que "config barra
dictador" salga como una ruta y no como tres palabras.

Después de un punto, un `?` o un `!` la oración siguiente arranca con
mayúscula, también cuando el punto lo tocaste con la tecla: "listo punto y
seguido mañana sigo" sale `listo. Mañana sigo`. Vale dentro de un mismo
dictado; la primera letra de un dictado nuevo la decide la flecha ↑.

**Un comando es una frase que sólo se dice cuando estás hablando de editar
texto.** Por eso existe `signo mayor` y no `mayor`, y `espacio espacio` y no
`espacio`: "el alfajor Capitán del Espacio es muy rico" tiene que salir tal
cual. Si alguno te molesta igual —`coma` y `barra` son palabras de todos los
días— se apaga sin tocar código.

**Y cuando querés la palabra y no el comando, decí `palabra` antes.** "venga y
palabra coma rico" sale `venga y coma rico`, y "juan palabra punto y coma pedro"
sale `juan punto y coma pedro`: `palabra` se come y el comando entero que sigue
va como texto. Si lo que sigue arranca un comando sin completarlo —"palabra
punto"— escapa esa sola palabra, y "palabra palabra" escribe `palabra`. Seguida
de cualquier otra cosa, o al final del dictado, `palabra` es la palabra de
siempre: "te digo una palabra linda" sale tal cual.

`punto final` es la excepción que se pidió a propósito: dictando se dice mucho
más seguido para pedir el punto que hablando para cerrar un asunto. El costo es
que "le puso punto final al asunto" sale cortado, y quien prefiera lo contrario
lo apaga desde la ventana.

**Los tuyos se agregan desde la configuración.** El botón *Editar los comandos…*
abre una ventana con la tabla entera —los de fábrica y los tuyos—: ahí cambiás lo
que escribe cualquiera, lo apagás, o agregás el que te falta. Es un renglón y ya
anda, sin reiniciar el dictado.

![El editor de comandos](docs/config-comandos.png)

Los que mandan teclas o borran —`enter`, `entre corchetes`, `borrá eso`— se ven
pero no se editan: lo que hacen no es texto y no hay valor de config que lo
escriba. Apagarlos sí se puede.

Es el mismo config.toml, y a mano se escribe así:

```toml
[commands]
enabled = true

[commands.replacements]
"dos puntos" = ":"
"flecha" = "→"
"coma" = ""        # apagar uno de fábrica
```

El espaciado de los tuyos se deduce del valor: si empieza con un signo de cierre
se pega a la palabra anterior, si termina en uno de apertura a la que sigue, y
si le ponés los espacios a mano se respetan los tuyos.

Los borrados alcanzan sólo a lo que dictaste en ese mismo dictado. "borrá eso"
dicho antes de decir nada no hace nada: el texto que ya estaba en tu editor no
lo escribió el dictado, y no es suyo para borrarlo. "borrar palabra" es la única
excepción — si todavía no dictaste ninguna, manda `Ctrl+Backspace`, que es lo
que hace falta para corregir la palabra anterior.

### Corregir con el teclado mientras hablás

Algunas cosas salen más rápido con un dedo que con la voz. Mientras grabás, con
la tecla del dictado apretada, estas cinco teclas corrigen el texto y no le
llegan a la ventana de atrás:

| tecla | qué hace |
|---|---|
| `↑` | el dictado arranca con mayúscula, como el principio de una oración |
| `↓` | el dictado arranca con minúscula, para seguir una oración empezada |
| `,` · `.` | mete la coma o el punto después de la última palabra que dijiste |
| barra espaciadora | mete un espacio ahí mismo |

Entre las dos flechas gana la última que tocaste; si no tocás ninguna, la
primera letra queda como la escribió el motor. La ventanita las muestra ya
aplicadas.

La coma y el punto se ubican contando las palabras que el motor llevaba
escuchadas cuando tocaste la tecla. Con `chrome` el texto en vivo va casi al
ritmo de la voz y el signo cae donde lo pensaste; con `faster-whisper` el texto
en vivo atrasa cerca de un segundo y el signo puede caer una o dos palabras
antes.

El espacio suma uno a los que ya habría: al principio separa el dictado de la
palabra que ya tenías escrita, y entre dos palabras deja dos.

En los primeros 180 ms, antes de que arranque la grabación, estas teclas siguen
siendo teclas comunes, y tocarlas cancela como cualquier otra.

## Traducción instantánea

Mientras hablás, tocá una letra y lo que dijiste se pega traducido. La `e` lo
pasa a inglés y la `p` a portugués, y las letras y los idiomas los elegís vos.

```
AltGr+Control_R  ─────────────────────────▶ se pega en castellano
AltGr+Control_R, tocás la e  ─────────────▶ se pega en inglés
AltGr+Control_R, tocás la e y la e  ──────▶ se pega en castellano otra vez
AltGr+Control_R, tocás la e y la p  ──────▶ se pega en portugués
```

**La letra es un interruptor, no un botón que hay que tener hundido.** Un toque
prende, otro apaga, y otra letra pisa a la anterior: podés empezar a hablar sin
haber decidido nada y tocarla sobre el final, o arrepentirte a mitad de la frase
y volver a tocarla. Mientras dictás, la ventanita muestra a dónde va
—"Escuchando · sale en inglés"— así no queda a ciegas.

**Cada dictado arranca sin idioma**, salvo que le digas lo contrario. Lo que
elegiste en el anterior no se arrastra, porque un dictado que sale traducido sin
que nadie lo pidiera se descubre después de pegarlo.

Para una conversación entera en otro idioma eso cansa, así que hay un tilde
—`translate.sticky`— que deja el idioma puesto: tocás la letra una vez y los
dictados que siguen salen igual, hasta que la toques de nuevo. Con el pegajoso
prendido la ventanita lo dice desde el "Escuchando", para que no dictes creyendo
que va en castellano.

![La ventanita mientras dictás para traducir](docs/overlay-traduciendo.png)

**La letra no se escribe en ningún lado.** Mientras dura la grabación, esas
teclas quedan agarradas por el dictador con un grab de X: no llegan a la
aplicación de adelante ni disparan su atajo —`Ctrl+E` en un navegador abre la
barra de búsqueda—. Fuera del dictado son teclas como cualquier otra.

### El segundo para arrepentirse

Una traducción puede salir torcida, y darse cuenta después de que se pegó en el
chat es tarde. Así que el texto traducido se muestra un momento en la ventanita
antes de pegarse:

- **`Esc`** cancela el pegado, y te deja la traducción en el portapapeles por si
  igual la querías.
- **La tecla del dictado** la da por buena y la pega sin esperar.
- Si no hacés nada, se pega sola cuando se acaba el tiempo.

![El segundo para cancelar el pegado](docs/overlay-antes-de-pegar.png)

Ese momento es `translate.preview_ms`, 1200 de fábrica; en `0` se pega derecho,
sin pausa. El dictado que no se tradujo se pega en el acto, como siempre.

### Qué traduce, y con qué

Traduce el traductor de Google, desde el mismo Chrome que te está escuchando.
**Sin API key y sin factura**, igual que el dictado.

De ahí sale la única restricción: **anda sólo con `engine = "chrome"`**. Whisper
transcribe local y no tiene con qué traducir, y con Google Cloud cada llamada se
factura —meter un servicio pago abajo de una tecla es una sorpresa cara—. Con
esos dos motores, la sección aparece apagada en la configuración y las letras no
hacen nada.

El idioma de origen se detecta solo, así que dictar en inglés y pedir portugués
también funciona, sin tocar el idioma del reconocimiento.

**Los comandos hablados corren antes de traducir.** Se dicen en castellano, y
mandarle "coma" al traductor devolvería la palabra *comma* escrita con letras en
vez del signo.

**Si el traductor no contesta**, se pega lo que dijiste con el aviso al lado. Un
dictado nunca se pierde por culpa de la traducción.

### De dónde sale la traducción

Google tiene dos traductores, y no traducen igual:

| | qué devuelve | cuánto tarda |
|---|---|---|
| **`web`** (de fábrica) | *Tomorrow I'm going to be a wreck* | ~1 segundo |
| `api` | *Tomorrow I'm going to be shit* | ~300 ms |

El de arriba es el de translate.google.com, el que traduce por sentido. El de
abajo es el endpoint público que usan las apps y las extensiones, que traduce
palabra por palabra. Se elige con `translate.mode`.

**Y con `web`, el endpoint sigue estando de red.** Si la página no contesta, el
dictado se pega igual —traducido por el otro camino— con el aviso al lado. Nunca
te quedás sin texto por culpa del traductor.

Conseguir el de arriba tuvo su gracia, y conviene saberlo antes de tocar esta
parte: **Google decide cuál te da según cuánto parezcas un navegador de
verdad.** Dos cosas lo delatan:

- **Que el navegador diga ser headless en su User-Agent.** Se arregla poniéndole
  el de un Chrome de escritorio, que es el mismo binario con otro nombre.
- **Que Chrome elija solo el puerto por el que se lo maneja.** Pedirle el puerto
  con un cero —que es lo que hace cualquier herramienta de automatización— le
  prende adentro una bandera que dice que lo están manejando, Google la lee y te
  sirve el traductor viejo. Con el puerto elegido de antemano, esa bandera queda
  apagada.

Y ese puerto abierto tiene una consecuencia que hubo que resolver aparte:
**Chrome deja de cerrarse cuando se cierra su última pestaña.** El dictado ya
sabía cerrar su propio Chrome cuando el dictador se moría de mala manera —la
página se da cuenta de que nadie contesta y se cierra—, y con el puerto abierto
eso dejaba un navegador entero vivo. Así que la página, además de cerrarse, le
pide al navegador que se cierre él: la dirección para pedírselo viene puesta en
la página, y Chrome la acepta porque al arrancarlo se le dice que confíe en ese
origen y en ninguno más.

**Lo que hay que saber del puerto:** mientras el dictado anda, ese Chrome queda
escuchando en un puerto de loopback por el que se lo puede manejar entero, y el
protocolo **no tiene autenticación de ninguna clase**. Medido: un programa
cualquiera corriendo en tu usuario se conecta sin nada y puede leer y manejar
las pestañas. El `--remote-allow-origins` de más arriba sólo filtra a los que
declaran venir de una página web —eso sí queda afuera—, y un programa nativo no
declara nada.

Lo que sí achica la exposición: es un Chrome dedicado sin tus sesiones ni tus
cookies, el puerto no sale de la máquina, el número cambia en cada arranque, y
existe sólo mientras la traducción por página está prendida. Con
`translate.mode = "api"` no se abre ningún puerto: se pierde la traducción por
sentido y queda la literal.

Por eso la traducción no sale de una API sino de la página: se escribe en el
cuadro de la izquierda y se lee lo que aparece a la derecha, que es exactamente
lo que hace una persona. El endpoint, aun llamándolo desde adentro de la propia
página de Google, devuelve el modelo viejo: le falta un token antifraude que el
JavaScript de Google arma para sus propios pedidos.

### Elegir las letras y los idiomas

En la pantalla de configuración hay una tabla: una letra a la izquierda, el
idioma a la derecha, y *Agregar un idioma* para sumar los que quieras.

![La tabla de idiomas en la configuración](docs/config-traduccion.png)

O en el archivo:

```toml
[translate]
enabled = true
mode = "web"               # web = como translate.google.com | api = el endpoint
sticky = false             # true = el idioma queda puesto para el dictado siguiente
preview_ms = 1200          # el ratito que se muestra antes de pegar
timeout_s = 20             # si el traductor tarda más, se pega lo que dijiste

[translate.keys]
e = "en"
p = "pt"
f = "fr"
j = "ja"
```

Los códigos son los de Google Translate: `en`, `pt`, `fr`, `it`, `de`, `ja`,
`zh-CN`… La pantalla de configuración ofrece 31, y el que falte se escribe a
mano acá y funciona igual.

`dictador doctor` te dice cómo quedó: a qué idioma manda cada letra, si el motor
que tenés puede traducir, y si alguna letra no está en tu teclado.

## Elegir motor

Hay tres, y se cambian sin reiniciar nada. Lo más cómodo es hacerle **click a la
ventanita** mientras dictás: eso corta el dictado y abre la configuración.

![La configuración](docs/config-web.png)

También desde la terminal:

```bash
dictador config web                      # la misma página, sin el daemon detrás
dictador config web --no-open            # servila y decime la URL, sin abrir ventana
dictador config set stt.engine chrome
```

| motor | dónde transcribe | cuesta | texto en vivo |
|---|---|---|---|
| `faster-whisper` | en tu máquina | gratis | sí |
| `chrome` | los servidores de Google | gratis | sí |
| `google` | Google Cloud | se paga por uso | no |

### Whisper local

El default. Transcribe en tu máquina, sin API key y sin mandarle la voz a nadie.
Necesita un `whisper-server` —el que viene con
[whisper.cpp](https://github.com/ggerganov/whisper.cpp)— escuchando al lado:

```bash
whisper-server -m models/ggml-small.bin --host 127.0.0.1 --port 8080
```

El modelo queda cargado ahí, así que cada dictado cuesta una llamada HTTP local
y el texto en vivo sigue siendo barato. Si el server no está, `dictador doctor`
te dice esta misma línea.

### Chrome, o cómo dictarle gratis a Google

Google tiene dos servicios de voz con el mismo apellido. **Cloud Speech-to-Text**
es el producto comercial: API key y factura por minuto. La **Web Speech API** es
la que Chrome le da gratis a las páginas —el microfonito de google.com, el
dictado de Android— y no se puede llamar desde afuera del browser, porque las
claves van compiladas adentro de Chrome.

El motor `chrome` la usa desde adentro: levanta un Chrome headless con una página
local servida por la propia app, y esa página reconoce y devuelve el texto.

Medido en una laptop con voz natural y la misma frase:

| motor | acierto | latencia al soltar |
|---|---|---|
| `chrome` | 100% | **0,12 s** |
| `faster-whisper small` int8 | 90% | 2,22 s |

Gratis, más exacto y unas veinte veces más rápido que Whisper local, y trae los
parciales en vivo de regalo porque los emite el propio Chrome.

Lo que estás pagando: **tu voz viaja a Google**, necesita internet, y hay un
Chrome residente ocupando ~200 MB de RAM. Es un endpoint interno de Chrome, así
que si Google lo cambia, se rompe. Por eso el default sigue siendo Whisper y
elegir este motor es una decisión tuya, explícita.

```bash
dictador config set stt.engine chrome
```

### Google Cloud Speech-to-Text

Para cuando querés la calidad de Google sin un Chrome residente, y no te importa
pagarla. Necesita una API key de
[console.cloud.google.com](https://console.cloud.google.com) → APIs →
Speech-to-Text → Credenciales:

```bash
dictador config set stt.engine google
dictador config set stt.google_api_key "AIza…"
```

O por entorno, para no dejarla escrita: `GOOGLE_API_KEY`.

Este motor no dibuja texto en vivo a propósito: cada parcial sería un viaje a la
red y una llamada facturada.

## Comandos

| comando | qué hace |
|---|---|
| `dictador run` | el daemon con la tecla global |
| `dictador shutdown` | para el que está andando |
| `dictador once` | graba una vez y escribe el texto en stdout |
| `dictador bench` | compara los motores con tu voz |
| `dictador doctor` | chequea que todo esté en su lugar |
| `dictador keys [filtro]` | lista las teclas del mapa actual |
| `dictador window [-w N]` | qué ve el dictador en la ventana de enfrente y cómo le pegaría |
| `dictador commands [--try "frase"]` | lista los comandos hablados, o prueba una frase |
| `dictador config [show\|init\|edit\|path\|set\|web]` | ver o editar la configuración |
| `dictador history [-n N]` | los últimos dictados |
| `dictador desktop [install\|uninstall\|status]` | ícono en el escritorio y entrada en el menú |
| `dictador service [install\|uninstall\|status]` | autostart en el login |

Todos aceptan `--json`, así que la CLI se puede scriptear:

```bash
dictador once -s 5 --json | jq -r .text
dictador doctor --json | jq '.checks[] | select(.ok == false)'
```

Exit codes: `0` salió bien · `1` error · `2` error de uso · `130` cancelado con
Ctrl+C.

## Configuración

Vive en `~/.config/dictador/config.toml`. `dictador config init` lo crea con
todos los valores comentados, y `dictador config edit` lo abre en tu `$EDITOR`.
En la pantalla de configuración la ruta es un link: al hacerle click el archivo
se abre con el editor que tengas —lo que digan `$VISUAL` o `$EDITOR` primero, y
si no dicen nada, el editor de texto que esté instalado—.

Si todavía no existe pero está el del `dictado` en Python
(`~/.config/dictado/config.toml`), se lee ese: el port arranca con la
configuración que la máquina ya tenía.

**Guardar no pisa los comentarios.** `dictador config set` edita la línea que
cambia y deja el resto del archivo intacto, incluidos los comentarios que
explican cada valor.

**El archivo se relee solo.** El dictador mira el config.toml mientras corre, y
un segundo después de que lo guardes ya está andando con lo nuevo: el motor se
rearma si cambiaste algo de `[stt]`, y la ventanita se muda si le cambiaste la
pantalla o el lugar. Tres cosas se agarran una sola vez al arrancar —la tecla,
el micrófono y que la ventanita exista— y esas te las avisa para que reinicies.
Si el archivo quedó con un error de sintaxis te lo dice y sigue andando con lo
de antes, y si estabas dictando cuando lo guardaste, la relectura espera a que
termines.

```toml
[hotkey]
key = "AltGr+Control_R"
mode = "hold"              # hold = push-to-talk | toggle = apretar/apretar
hold_threshold_ms = 180
cancel_on_other_key = true

[audio]
device = ""                # vacío = fuente default de PipeWire
sample_rate = 16000

[stt]
engine = "faster-whisper"  # faster-whisper | chrome | google
whisper_server_url = "http://127.0.0.1:8080"
language = "es"            # "" para autodetectar
partial_interval_ms = 900
initial_prompt = ""        # jerga o nombres propios que quieras que acierte

[action]
on_release = "paste"       # paste | type | clipboard | keep_open
restore_focus = true
trailing_space = false     # también se tilda en la configuración
strip_final_period = false
keep_in_clipboard = true   # false = el portapapeles vuelve a lo que tenías

[overlay]
enabled = true
screen = "mouse"           # mouse | focus | primary | all | "HDMI-1"
position = "bottom-center" # las 4 esquinas, top/bottom-center, o center
font_size = 19             # en puntos, al DPI de tu pantalla
hide_delay_ms = 1400

[limits]
max_seconds = 120
min_seconds = 0.35

[commands]
enabled = true             # los comandos hablados: "coma", "entre corchetes"…

[commands.replacements]
# "dos puntos" = ":"       # los tuyos; un valor vacío apaga uno de fábrica

[translate]
enabled = true             # traducir según la letra que toques mientras hablás
mode = "web"               # web = como translate.google.com | api = el endpoint
sticky = false             # el idioma queda puesto para el dictado siguiente
preview_ms = 1200          # el ratito para leerla y cancelar con Esc
timeout_s = 20

[translate.keys]
e = "en"                   # la letra que tocás → el idioma al que va
p = "pt"
```

## Cómo está hecho

Casi todo es previsible. Estas cuatro no lo son, y por eso están explicadas.

**La tecla se escucha sin agarrarla.** Un atajo global del escritorio avisa del
press y nunca del release, y el push-to-talk necesita los dos. La solución es
XInput2 en crudo sobre la root window: nos enteramos de todo y la tecla sigue
sirviendo para el resto del sistema. Dos detalles que costaron: `xgb` —la
librería X11 de Go— **no trae la extensión XInput**, así que las dos peticiones
que hacen falta van armadas byte a byte; y su read loop lee los eventos de a 32
bytes fijos sin consumir el payload extra que un GenericEvent puede traer
detrás, así que el socket va envuelto en un filtro que los reencuadra. Sin eso,
el día que un teclado reporte valuadores la conexión X entera queda basura.

**Los modificadores se le preguntan a X.** Acumular presses y releases parece
más simple hasta que otra app agarra el teclado y se pierde un release: ese
modificador queda marcado como apretado para siempre. `QueryKeymap` dice cuáles
están hundidas de verdad, ahora.

**Con la tecla agarrada, el soltado no vuelve.** La letra que elige el idioma se
agarra mientras dictás para que no se escape a la app de adelante, y con el
agarre puesto X entrega el apretón y nunca el soltado. Distinguir un toque nuevo
del repetido que X manda sola mientras la tenés hundida no se puede hacer
llevando la cuenta de qué está apretado: se hace con la marca que el propio
evento trae, que dice si lo generó un dedo o el repetidor.

**El portapapeles es del daemon.** En X, el que copió es el que sirve el
contenido cuando alguien pega. La versión Python dejaba un `xclip` vivo por
dictado; acá la app es dueña de la selección ella misma. La trampa: tomar la
selección con un timestamp posterior al reloj del servidor **se ignora en
silencio** —sin error, sin nada, el portapapeles simplemente queda vacío—, así
que la hora se le pide al servidor antes de pedirle la selección.

**El pegado va al foco real.** Mandarle el evento a una ventana puntual
significa `XSendEvent`, y media docena de toolkits descarta los eventos
sintéticos. Se activa la ventana y se teclea al foco, con los modificadores que
estén hundidos soltados primero: si soltás el dictado con AltGr todavía apretada,
un Ctrl+V sintético saldría como Ctrl+AltGr+V y no pegaría nada.

**El overlay se dibuja a mano.** Es una ventana ARGB de 32 bits
override-redirect: el gestor de ventanas no la toca, no la decora y no le da el
teclado, que es lo que hace falta para que no te robe el cursor del campo al que
le estás dictando. El cuadro se rasteriza con `x/image` —rectángulo redondeado,
texto antialiaseado con la fuente que reporte `fc-match`— y se manda con
`PutImage` en bandas de filas, porque una imagen entera de 780 píxeles de ancho
no entra en un solo pedido de X.

**Un punto no es un píxel.** El tamaño de la letra se escribe en puntos, y un
punto es 1/72 de pulgada: para pasarlo a píxeles hay que saber cuántos entran en
una pulgada de esta pantalla. Rasterizar a 72 DPI —que es lo que uno pone sin
pensar— es tomar un punto por un píxel y dejar la letra un 25% más chica que la
de cualquier toolkit. El DPI sale de `Xft.dpi`, que es lo que miran Qt y GTK, y
si no está se calcula de las dimensiones físicas que reporta el servidor. Con él
crece la letra y crece el resto del cuadro: si sólo creciera la letra, el texto
se comería el margen.

**Las pantallas no son "screens".** En X11 todos tus monitores viven adentro de
una sola pantalla lógica, pegados en un rectángulo grande, así que
`Screen.WidthInPixels` es el escritorio entero. Centrar ahí la ventanita en un
setup de tres monitores la parte al medio, justo sobre el borde entre dos.
Quién es cada pantalla —y dónde empieza— lo sabe RandR, y de ahí sale la
elección de en cuál aparecer.

## Verificar que anda

```bash
bash tests/run-all.sh
```

Corre `gofmt`, `go vet`, los tests unitarios, el detector de race conditions, un
chequeo de que el overlay efectivamente dibuje (abre la ventana en cada estado y
mide que la pantalla deje de estar negra, dejando las capturas para mirarlas), y
un end-to-end sobre un display virtual (`Xvfb`) que recorre el camino completo:
mantiene la tecla, graba, transcribe contra un motor de mentira, y verifica que
el texto llegue al portapapeles **y** que el Ctrl+V sintético lo deposite en una
ventana que espera el pegado. Es la única forma de saber que el hotkey, el foco
y el pegado siguen funcionando juntos.

El último de la lista es el de la letra que elige el idioma: dicta manteniendo
la `e`, verifica que el dictado salga marcado para traducir, y —lo que más
importa— que esa `e` **no** haya llegado a la ventana de adelante. Después
repite lo mismo con la traducción apagada, donde la letra sí tiene que llegar:
sin esa segunda mitad, la primera podría estar pasando por cualquier motivo.

## Limitaciones

**X11 solamente.** En Wayland ninguna app puede escuchar el teclado global ni
tipear en otra ventana, y eso es a propósito. La salida es el portal
`GlobalShortcuts` con `layer-shell` y `libei`, y todavía no está.

**El texto en vivo depende del motor.** Con `chrome` y con `faster-whisper` se
dibuja mientras hablás; con `google` no, porque cada parcial se factura.

**La ventanita necesita un compositor.** Se dibuja sobre una ventana ARGB de 32
bits, así que en una sesión sin composición no habría transparencia. Cuando la
pantalla no ofrece un visual de 32 bits —o cuando no hay ninguna fuente
TrueType—, el daemon lo dice y cae a una notificación del escritorio que se
actualiza en el lugar.

**Whisper local necesita un server aparte.** El binario no trae el modelo
adentro: habla con un `whisper-server` por HTTP local. Meter `libwhisper` en el
binario es posible y trae CGO con él, que es lo que este port viene esquivando.
