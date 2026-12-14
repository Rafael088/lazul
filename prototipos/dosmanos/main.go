// Prototipo de dos manos (11-dic-2026): una página que registra los toques
// que recibe (pointer, touch, click, contextmenu, scroll) y los manda a este
// servidor, que los escribe en una línea JSON por evento con la ventana que
// los vio (?v=A, ?v=B). Se usa con prototipos/tactil (órdenes dos,
// sostener, dosarrastres) para ver si dos dedos virtuales en dos sitios
// llegan como dos toques independientes.
//
//	go run ./prototipos/dosmanos [-puerto 8139] > eventos.jsonl
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

const pagina = `<!doctype html><meta charset=utf-8><title>dos manos</title>
<style>
body{margin:0;font:16px system-ui;background:#111;color:#eee}
#cab{position:fixed;top:0;left:0;right:0;padding:8px;background:#222;z-index:2}
#lista div{height:80px;border-bottom:1px solid #333;padding:8px}
#boton{display:block;margin:12px;padding:24px;font-size:20px}
</style>
<div id=cab>ventana <b id=v></b> · <span id=n>0</span> eventos</div>
<div style="height:60px"></div>
<button id=boton>botón</button>
<div id=lista></div>
<script>
const v=new URLSearchParams(location.search).get('v')||'?';
document.getElementById('v').textContent=v;
const lista=document.getElementById('lista');
for(let i=0;i<200;i++){const d=document.createElement('div');d.textContent='fila '+i;lista.appendChild(d)}
let n=0;const cola=[];
function anota(e){n++;document.getElementById('n').textContent=n;cola.push(Object.assign({v,t:Math.round(performance.timeOrigin+performance.now())},e))}
setInterval(()=>{if(!cola.length)return;const b=JSON.stringify(cola.splice(0));fetch('/log',{method:'POST',body:b})},100);
for(const k of ['pointerdown','pointerup','pointercancel'])addEventListener(k,e=>anota({ev:k,id:e.pointerId,tipo:e.pointerType,prim:e.isPrimary,x:Math.round(e.clientX),y:Math.round(e.clientY)}),true);
for(const k of ['touchstart','touchend','touchcancel'])addEventListener(k,e=>anota({ev:k,toques:e.touches.length,aqui:e.targetTouches.length,cambian:e.changedTouches.length}),{capture:true,passive:true});
addEventListener('click',e=>anota({ev:'click',x:Math.round(e.clientX),y:Math.round(e.clientY),en:e.target.id||e.target.tagName}),true);
addEventListener('contextmenu',e=>anota({ev:'contextmenu'}),true);
let ultimo=0;addEventListener('scroll',()=>{const y=Math.round(scrollY);if(Math.abs(y-ultimo)>=50){anota({ev:'scroll',y});ultimo=y}},true);
addEventListener('scrollend',()=>anota({ev:'scrollend',y:Math.round(scrollY)}),true);
addEventListener('gesturestart',()=>anota({ev:'gesture'}),true);
let zoom=visualViewport.scale;visualViewport.addEventListener('resize',()=>{if(visualViewport.scale!==zoom){zoom=visualViewport.scale;anota({ev:'zoom',escala:zoom})}});
</script>`

func main() {
	puerto := flag.Int("puerto", 8139, "puerto en 127.0.0.1")
	flag.Parse()
	var mu sync.Mutex
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pagina)
	})
	http.HandleFunc("/log", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		mu.Lock()
		os.Stdout.Write(append(b, '\n'))
		mu.Unlock()
	})
	dir := fmt.Sprintf("127.0.0.1:%d", *puerto)
	fmt.Fprintln(os.Stderr, "dos manos en http://"+dir+"/?v=A")
	if err := http.ListenAndServe(dir, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
