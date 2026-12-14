// Prototipo (11-dic-2026): ¿Hyprland deja usar a la vez el táctil virtual
// (una mano) y el puntero absoluto con clic (la otra) en dos ventanas
// distintas? Usa los adaptadores reales de platform. Se mira con la página de
// prototipos/dosmanos abierta en dos ventanas (A a la izquierda, B a la
// derecha) en el monitor indicado.
//
//	go run ./prototipos/tactilpuntero -monitor DP-1 [escenario...]
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Rafael088/lazul/platform"
	"github.com/Rafael088/lazul/platform/real"
)

type prueba struct {
	ctx context.Context
	s   platform.Sistema
}

func (p prueba) dedo(x, y float64, abajo bool) {
	pts := []platform.TouchPoint{}
	if abajo {
		pts = append(pts, platform.TouchPoint{Slot: 0, X: x, Y: y, Down: true})
	}
	if err := p.s.TouchScreen.Frame(p.ctx, pts); err != nil {
		fmt.Fprintln(os.Stderr, "táctil:", err)
	}
}

func (p prueba) raton(x, y float64) {
	if err := p.s.AbsolutePointer.MoveAbsolute(p.ctx, x, y); err != nil {
		fmt.Fprintln(os.Stderr, "puntero:", err)
	}
}

func (p prueba) boton(abajo bool) {
	if err := p.s.AbsolutePointer.Button(p.ctx, abajo); err != nil {
		fmt.Fprintln(os.Stderr, "botón:", err)
	}
}

func espera(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func main() {
	monitor := flag.String("monitor", "DP-1", "monitor donde están las dos ventanas")
	flag.Parse()
	ctx := context.Background()
	p := prueba{ctx, real.New()}
	if err := p.s.TouchScreen.Prepare(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "preparar táctil:", err)
		os.Exit(1)
	}
	if err := p.s.AbsolutePointer.Prepare(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "preparar puntero:", err)
		os.Exit(1)
	}
	if err := p.s.Displays.Target(ctx, *monitor); err != nil {
		fmt.Fprintln(os.Stderr, "monitor:", err)
		os.Exit(1)
	}
	espera(800)
	ax, bx, y := .25, .75, .5
	escenarios := map[string]func(){
		// 1: el dedo apoyado en A (400 ms); a los 150 ms el ratón hace clic en B.
		"dedo-y-clic": func() {
			p.raton(bx, y)
			espera(100)
			p.dedo(ax, y, true)
			espera(150)
			p.boton(true)
			espera(60)
			p.boton(false)
			espera(190)
			p.dedo(ax, y, false)
		},
		// 2: el botón del ratón apretado en B (400 ms); a los 150 ms el dedo toca A.
		"clic-y-dedo": func() {
			p.raton(bx, y)
			espera(100)
			p.boton(true)
			espera(150)
			p.dedo(ax, y, true)
			espera(60)
			p.dedo(ax, y, false)
			espera(190)
			p.boton(false)
		},
		// 3: los dos a la vez, en el mismo instante, y sueltan juntos.
		"a-la-vez": func() {
			p.raton(bx, y)
			espera(100)
			p.dedo(ax, y, true)
			p.boton(true)
			espera(80)
			p.dedo(ax, y, false)
			p.boton(false)
		},
		// 4: el dedo arrastra en A (scroll) mientras el ratón hace clic en B.
		"scroll-y-clic": func() {
			p.raton(bx, y)
			espera(100)
			for i := 0; i <= 50; i++ {
				p.dedo(ax, .8-.5*float64(i)/50, true)
				if i == 20 {
					p.boton(true)
				}
				if i == 28 {
					p.boton(false)
				}
				espera(8)
			}
			p.dedo(ax, .3, false)
		},
		// 5: el ratón se mueve en B mientras el dedo está apoyado y quieto en A.
		"mover-con-dedo": func() {
			p.raton(bx, y)
			espera(100)
			p.dedo(ax, y, true)
			for i := 0; i <= 30; i++ {
				p.raton(bx, .3+.4*float64(i)/30)
				espera(8)
			}
			p.boton(true)
			espera(60)
			p.boton(false)
			espera(50)
			p.dedo(ax, y, false)
		},
	}
	orden := flag.Args()
	if len(orden) == 0 {
		orden = []string{"dedo-y-clic", "clic-y-dedo", "a-la-vez", "scroll-y-clic", "mover-con-dedo"}
	}
	for _, n := range orden {
		f, ok := escenarios[n]
		if !ok {
			fmt.Fprintln(os.Stderr, "escenario desconocido:", n)
			os.Exit(2)
		}
		fmt.Println("escenario", n, time.Now().UnixMilli())
		f()
		espera(1500)
	}
	fmt.Println("fin", time.Now().UnixMilli())
}
