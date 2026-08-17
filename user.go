package models

import "time"

// ─── Roles ───────────────────────────────────────────────────────────────────

const (
	RoleAdmin    = "admin"
	RoleEmployee = "employee"
)

type Role struct {
	ID          string
	Name        string
	Description string
	Permissions []string // qué secciones puede ver
}

// Catálogo de roles con sus permisos de sección
var Roles = map[string]Role{
	RoleAdmin: {
		ID:          RoleAdmin,
		Name:        "Administrador",
		Description: "Acceso completo al sistema",
		Permissions: []string{
			"metrics",
			"consumption_chart",
			"solar_panels",
			"maintenance_alerts",
		},
	},
	RoleEmployee: {
		ID:          RoleEmployee,
		Name:        "Empleado",
		Description: "Acceso limitado a paneles y alertas",
		Permissions: []string{
			"solar_panels",
			"maintenance_alerts",
		},
	},
}

// ─── User ─────────────────────────────────────────────────────────────────────

type User struct {
	ID           string
	FullName     string
	Email        string
	PasswordHash string
	RoleID       string
	CreatedAt    time.Time
}

// Devuelve el Role completo del usuario
func (u *User) Role() Role {
	return Roles[u.RoleID]
}

// Verifica si el usuario tiene permiso sobre una sección
func (u *User) Can(section string) bool {
	role := u.Role()
	for _, p := range role.Permissions {
		if p == section {
			return true
		}
	}
	return false
}

// ─── Session ──────────────────────────────────────────────────────────────────

type Session struct {
	ID        string
	UserID    string
	CreatedAt time.Time
	ExpiresAt time.Time
}
