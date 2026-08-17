package main

import (
	"fmt"
	"html/template"
	"net/http"

	"energia/handlers"
	"energia/middleware"
	"energia/store"
)

func main() {
	s := store.New()

	funcMap := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"mul": func(a, b float64) float64 { return a * b },
		"divf": func(a, b int) float64 {
			if b == 0 { return 0 }
			return float64(a) / float64(b)
		},
		"not": func(b bool) bool { return !b },
		"slice": func(s string, i, j int) string {
			r := []rune(s)
			if i < 0 { i = 0 }
			if j > len(r) { j = len(r) }
			return string(r[i:j])
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFiles(
		"templates/login.html",
		"templates/register.html",
		"templates/dashboard.html",
	)
	if err != nil {
		fmt.Printf("❌ Error cargando templates: %v\n", err)
		return
	}

	authH := handlers.NewAuthHandler(s, tmpl)
	dashH := handlers.NewDashboardHandler(tmpl)

	// ─── Rutas públicas ───────────────────────────────────────────────────────
	http.HandleFunc("/", authH.Login)
	http.HandleFunc("/auth/register", authH.Register)
	http.HandleFunc("/auth/logout", authH.Logout)
	http.HandleFunc("/auth/request-reset", authH.RequestReset)
	http.HandleFunc("/auth/verify", authH.VerifyOTP)
	http.HandleFunc("/auth/update-password", authH.UpdatePassword)

	// ─── Rutas protegidas ─────────────────────────────────────────────────────
	http.HandleFunc("/dashboard", middleware.RequireAuth(s, dashH.Show))

	fmt.Println("🚀 Servidor corriendo en: http://localhost:8080")
	fmt.Println("   ┌─ Admin:    admin@energia.com  / 123456")
	fmt.Println("   └─ Registro: http://localhost:8080/auth/register")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	}
}