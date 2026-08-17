package handlers

import (
	"html/template"
	"net/http"
	"time"

	"energia/middleware"
	"energia/models"
)

type DashboardHandler struct {
	templates *template.Template
}

func NewDashboardHandler(tmpl *template.Template) *DashboardHandler {
	return &DashboardHandler{templates: tmpl}
}

// ─── Datos del dashboard ──────────────────────────────────────────────────────

type EnergyMetrics struct {
	CurrentConsumption float64
	DailyConsumption   float64
	MonthlySavings     float64
	SolarGeneration    float64
}

type SolarPanel struct {
	ID         string
	Name       string
	Status     string // "active" | "warning" | "inactive"
	Efficiency int
	Output     float64
}

type MaintenanceAlert struct {
	ID          string
	Type        string // "critical" | "warning" | "info"
	Title       string
	Description string
	Location    string
	Date        string
}

type ConsumptionPoint struct {
	Hour        string
	Consumption int
}

type DashboardData struct {
	User        *models.User
	Metrics     EnergyMetrics
	Panels      []SolarPanel
	Alerts      []MaintenanceAlert
	Consumption []ConsumptionPoint
	// Permisos de sección
	CanMetrics      bool
	CanChart        bool
	CanPanels       bool
	CanAlerts       bool
	CurrentYear     int
}

// ─── Handler principal ────────────────────────────────────────────────────────

func (h *DashboardHandler) Show(w http.ResponseWriter, r *http.Request) {
	user := middleware.UserFromContext(r)

	data := DashboardData{
		User:        user,
		Metrics:     mockMetrics(),
		Panels:      mockPanels(),
		Alerts:      mockAlerts(),
		Consumption: mockConsumption(),
		// Permisos según rol
		CanMetrics:  user.Can("metrics"),
		CanChart:    user.Can("consumption_chart"),
		CanPanels:   user.Can("solar_panels"),
		CanAlerts:   user.Can("maintenance_alerts"),
		CurrentYear: time.Now().Year(),
	}

	if err := h.templates.ExecuteTemplate(w, "dashboard.html", data); err != nil {
		http.Error(w, "Error al cargar el dashboard", http.StatusInternalServerError)
	}
}

// ─── Datos mock (equivalente a mockData.ts) ───────────────────────────────────

func mockMetrics() EnergyMetrics {
	return EnergyMetrics{
		CurrentConsumption: 342.5,
		DailyConsumption:   4820,
		MonthlySavings:     15240,
		SolarGeneration:    287.3,
	}
}

func mockPanels() []SolarPanel {
	return []SolarPanel{
		{ID: "1", Name: "Panel Solar A - Techo Norte", Status: "active", Efficiency: 94, Output: 125.4},
		{ID: "2", Name: "Panel Solar B - Techo Sur", Status: "active", Efficiency: 91, Output: 118.2},
		{ID: "3", Name: "Panel Solar C - Fachada Este", Status: "warning", Efficiency: 78, Output: 43.7},
	}
}

func mockAlerts() []MaintenanceAlert {
	return []MaintenanceAlert{
		{
			ID: "1", Type: "warning",
			Title:       "Eficiencia reducida en Panel C",
			Description: "Panel solar operando por debajo del 80% de eficiencia",
			Location:    "Fachada Este", Date: "1 Abr 2026",
		},
		{
			ID: "2", Type: "info",
			Title:       "Mantenimiento preventivo programado",
			Description: "Revisión trimestral de sistemas fotovoltaicos",
			Location:    "Todos los paneles", Date: "5 Abr 2026",
		},
		{
			ID: "3", Type: "critical",
			Title:       "Pico de consumo detectado",
			Description: "Consumo inusual en planta 3 - Verificar equipos HVAC",
			Location:    "Planta 3 - Zona B", Date: "31 Mar 2026",
		},
	}
}

func mockConsumption() []ConsumptionPoint {
	return []ConsumptionPoint{
		{"00:00", 180}, {"02:00", 165}, {"04:00", 155}, {"06:00", 210},
		{"08:00", 385}, {"10:00", 425}, {"12:00", 398}, {"14:00", 410},
		{"16:00", 395}, {"18:00", 365}, {"20:00", 280}, {"22:00", 220},
	}
}
