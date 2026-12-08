package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestManejadorSirveElClipSoloSiHay(t *testing.T) {
	clip := filepath.Join(t.TempDir(), "clip.webm")
	if err := os.WriteFile(clip, []byte("webm"), 0o644); err != nil {
		t.Fatal(err)
	}
	pedir := func(h http.Handler, ruta string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		return w
	}
	if w := pedir(manejadorApp{clip: clip}, "/prueba/clip"); w.Code != 200 || w.Body.String() != "webm" {
		t.Fatalf("con clip: %d %q", w.Code, w.Body.String())
	}
	if w := pedir(manejadorApp{}, "/prueba/clip"); w.Code != 404 {
		t.Fatalf("sin LAZUL_CLIP no se sirve nada: %d", w.Code)
	}
	cam := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("cuadro")) })
	if w := pedir(manejadorApp{cam: cam, clip: clip}, "/camara/cuadro"); w.Body.String() != "cuadro" {
		t.Fatalf("la cámara debía seguir llegando: %q", w.Body.String())
	}
}

func TestOrdenArranqueRechazaLoDesconocido(t *testing.T) {
	var b bytes.Buffer
	if err := ordenArranque("quizas", nil, &b); err == nil {
		t.Fatal("debía rechazar «quizas»")
	}
	// estado solo lee: no escribe nada en el sistema.
	if err := ordenArranque("estado", nil, &b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("arranque al iniciar sesión")) {
		t.Fatalf("salida: %q", b.String())
	}
}
