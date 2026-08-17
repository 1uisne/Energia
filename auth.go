package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"net/smtp"
	"time"

	"energia/store"
)

const (
	smtpHost     = "smtp.gmail.com"
	smtpPort     = "587"
	smtpEmail    = "luisne035@gmail.com"
	smtpPassword = "lwvzhbnhyjwatvtm"
)

type AuthHandler struct {
	store     *store.Store
	templates *template.Template
}

func NewAuthHandler(s *store.Store, tmpl *template.Template) *AuthHandler {
	return &AuthHandler{store: s, templates: tmpl}
}

type authPageData struct {
	View    string
	Email   string
	Error   string
	Success string
}

// ─── Login ────────────────────────────────────────────────────────────────────

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if cookie, err := r.Cookie("session_id"); err == nil {
		if _, err := h.store.GetSession(cookie.Value); err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:   "session_id",
				Value:  "",
				Path:   "/",
				MaxAge: -1,
			})
		} else {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
	}

	errorMsg := ""
	successMsg := ""

	if r.URL.Query().Get("error") == "session" {
		errorMsg = "Tu sesión expiró. Por favor inicia sesión nuevamente."
	}
	if r.URL.Query().Get("success") == "registered" {
		successMsg = "¡Cuenta creada exitosamente! Ya puedes iniciar sesión."
	}
	if r.URL.Query().Get("success") == "password_updated" {
		successMsg = "✅ ¡Contraseña actualizada! Ya puedes iniciar sesión con tu nueva clave."
	}

	if r.Method == http.MethodPost {
		email    := r.FormValue("email")
		password := r.FormValue("password")

		user, err := h.store.AuthenticateUser(email, password)
		if err != nil {
			h.render(w, "login.html", authPageData{
				View:  "login",
				Error: "Credenciales inválidas. Verifica tu correo y contraseña.",
			})
			return
		}

		sess, err := h.store.CreateSession(user.ID)
		if err != nil {
			h.render(w, "login.html", authPageData{
				View:  "login",
				Error: "Error interno. Intenta de nuevo.",
			})
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sess.ID,
			Path:     "/",
			HttpOnly: true,
			Expires:  sess.ExpiresAt,
		})

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	h.render(w, "login.html", authPageData{
		View:    "login",
		Error:   errorMsg,
		Success: successMsg,
	})
}

// ─── Register ─────────────────────────────────────────────────────────────────

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		fullName := r.FormValue("fullName")
		email    := r.FormValue("email")
		password := r.FormValue("password")
		role     := r.FormValue("role")

		if fullName == "" || email == "" || password == "" {
			h.render(w, "register.html", authPageData{
				Error: "Todos los campos son obligatorios.",
			})
			return
		}
		if len(password) < 6 {
			h.render(w, "register.html", authPageData{
				Error: "La contraseña debe tener al menos 6 caracteres.",
			})
			return
		}

		_, err := h.store.CreateUser(fullName, email, password, role)
		if err != nil {
			msg := "Error al crear la cuenta."
			if err == store.ErrEmailTaken {
				msg = "Ese correo ya está registrado. Intenta con otro."
			} else if err == store.ErrInvalidRole {
				msg = "Rol inválido seleccionado."
			}
			h.render(w, "register.html", authPageData{Error: msg})
			return
		}

		fmt.Printf("✅ Usuario registrado: %s <%s> [%s]\n", fullName, email, role)
		http.Redirect(w, r, "/?success=registered", http.StatusSeeOther)
		return
	}

	h.render(w, "register.html", authPageData{})
}

// ─── Logout ───────────────────────────────────────────────────────────────────

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_id"); err == nil {
		h.store.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:    "session_id",
		Value:   "",
		Path:    "/",
		Expires: time.Unix(0, 0),
		MaxAge:  -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ─── Paso 1: Solicitar reset ──────────────────────────────────────────────────

func (h *AuthHandler) RequestReset(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email := r.FormValue("email")

		_, err := h.store.GetUserByEmail(email)
		if err != nil {
			h.render(w, "login.html", authPageData{
				View:  "forgot",
				Error: "No encontramos una cuenta con ese correo.",
			})
			return
		}

		code := store.GenerateOTPCode()
		h.store.SaveOTP(email, code)

		if err := sendOTPEmail(email, code); err != nil {
			fmt.Printf("⚠️  Error enviando correo a %s: %v\n", email, err)
			fmt.Printf("📧 Código OTP para %s: %s\n", email, code)
			h.render(w, "login.html", authPageData{
				View:  "verify",
				Email: email,
				Error: "No se pudo enviar el correo. Código disponible en la consola del servidor.",
			})
			return
		}

		fmt.Printf("📧 Código OTP enviado a %s\n", email)
		h.render(w, "login.html", authPageData{View: "verify", Email: email})
		return
	}

	h.render(w, "login.html", authPageData{View: "forgot"})
}

// ─── Paso 2: Verificar OTP ────────────────────────────────────────────────────

func (h *AuthHandler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email   := r.FormValue("email")
		otpCode := r.FormValue("otpCode")

		if err := h.store.VerifyOTP(email, otpCode); err != nil {
			msg := "Código incorrecto. Intenta de nuevo."
			if err == store.ErrOTPNotFound {
				msg = "El código expiró (válido 10 min). Solicita uno nuevo."
			}
			h.render(w, "login.html", authPageData{
				View:  "verify",
				Email: email,
				Error: msg,
			})
			return
		}

		h.render(w, "login.html", authPageData{
			View:  "new_password",
			Email: email,
		})
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ─── Paso 3: Guardar nueva contraseña ────────────────────────────────────────

func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		email       := r.FormValue("email")
		newPassword := r.FormValue("newPassword")
		confirmPass := r.FormValue("confirmPassword")

		if len(newPassword) < 6 {
			h.render(w, "login.html", authPageData{
				View:  "new_password",
				Email: email,
				Error: "La contraseña debe tener al menos 6 caracteres.",
			})
			return
		}
		if newPassword != confirmPass {
			h.render(w, "login.html", authPageData{
				View:  "new_password",
				Email: email,
				Error: "Las contraseñas no coinciden. Intenta de nuevo.",
			})
			return
		}

		if err := h.store.UpdatePassword(email, newPassword); err != nil {
			h.render(w, "login.html", authPageData{
				View:  "new_password",
				Email: email,
				Error: "Error al actualizar. Intenta de nuevo.",
			})
			return
		}

		fmt.Printf("🔑 Contraseña actualizada para: %s\n", email)
		go sendConfirmationEmail(email)
		http.Redirect(w, r, "/?success=password_updated", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ─── Envío OTP ────────────────────────────────────────────────────────────────

func sendOTPEmail(toEmail, code string) error {
	auth := smtp.PlainAuth("", smtpEmail, smtpPassword, smtpHost)

	subject := "Código de recuperación - Energía Inteligente"
	body := fmt.Sprintf(`Hola,

Recibiste este correo porque solicitaste recuperar tu contraseña en Energía Inteligente.

Tu código de verificación es:

    %s

Este código es válido por 10 minutos.
Si no solicitaste esto, ignora este correo.

— Sistema de Gestión Energética`, code)

	msg := fmt.Sprintf(
		"From: Energía Inteligente <%s>\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		smtpEmail, toEmail, subject, body,
	)

	return smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		smtpEmail,
		[]string{toEmail},
		[]byte(msg),
	)
}

// ─── Confirmación de cambio de contraseña ─────────────────────────────────────

func sendConfirmationEmail(toEmail string) {
	auth := smtp.PlainAuth("", smtpEmail, smtpPassword, smtpHost)

	subject := "Contraseña actualizada - Energía Inteligente"
	body := `Hola,

Tu contraseña ha sido actualizada exitosamente en Energía Inteligente.

Si no realizaste este cambio, contacta al administrador del sistema inmediatamente.

— Sistema de Gestión Energética`

	msg := fmt.Sprintf(
		"From: Energía Inteligente <%s>\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		smtpEmail, toEmail, subject, body,
	)

	smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		smtpEmail,
		[]string{toEmail},
		[]byte(msg),
	)
}

// ─── Render ───────────────────────────────────────────────────────────────────

func (h *AuthHandler) render(w http.ResponseWriter, tmpl string, data authPageData) {
	if err := h.templates.ExecuteTemplate(w, tmpl, data); err != nil {
		http.Error(w, "Error al renderizar la página", http.StatusInternalServerError)
	}
}