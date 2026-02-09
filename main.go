package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"notificaciones_pro/config"
	"notificaciones_pro/internal/repositories"
)

// Constantes de la aplicación
const (
	defaultPort = "8080"
)

var repo *repositories.Repo

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type NotifyRequest struct {
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

type Notification struct {
	TS      time.Time `json:"ts"`
	Subject string    `json:"subject"`
	Message string    `json:"message"`
}

// Middleware para logging básico y recuperación de pánicos
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Pánico recuperado: %v", err)
				http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
			}
			log.Printf("%s %s %s %v", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	log.Println("🚀 Iniciando Notificaciones Pro...")

	// Intentar conectar a la base de datos
	config.ConnectDB()
	db := config.DB

	if db == nil {
		log.Println("⚠️ Funcionando en modo SIN PERSISTENCIA")
		log.Println("   - Los datos no se guardarán")
		log.Println("   - Para habilitar BD, configura el archivo .env")
		log.Println("   - Ver env_example.txt para la configuración")
	} else {
		repo = repositories.New(db)
		log.Println("✅ Base de datos conectada correctamente")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", registerHandler(db))
	mux.HandleFunc("/api/login", loginHandler(db))
	mux.HandleFunc("/api/notify", notifyHandler(db))
	mux.HandleFunc("/api/notifications/history", historyHandler(db))
	mux.HandleFunc("/api/templates", templatesHandler(db))
	mux.HandleFunc("/api/stats", statsHandler(db))
	mux.HandleFunc("/api/contacts", contactsHandler(db))

	// Handler para archivos HTML con logs de depuración
	mux.HandleFunc("/register.html", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Solicitado: /register.html desde %s", r.RemoteAddr)
		if _, err := os.Stat("web/register.html"); os.IsNotExist(err) {
			log.Printf("❌ Archivo NO encontrado: web/register.html")
			http.Error(w, "Archivo register.html no encontrado", http.StatusNotFound)
			return
		}
		log.Printf("✅ Sirviendo: web/register.html")
		http.ServeFile(w, r, "web/register.html")
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Solicitado: /login.html desde %s", r.RemoteAddr)
		if _, err := os.Stat("web/login.html"); os.IsNotExist(err) {
			log.Printf("❌ Archivo NO encontrado: web/login.html")
			http.Error(w, "Archivo login.html no encontrado", http.StatusNotFound)
			return
		}
		log.Printf("✅ Sirviendo: web/login.html")
		http.ServeFile(w, r, "web/login.html")
	})
	mux.HandleFunc("/dashboard.html", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Solicitado: /dashboard.html desde %s", r.RemoteAddr)
		if _, err := os.Stat("web/dashboard.html"); os.IsNotExist(err) {
			log.Printf("❌ Archivo NO encontrado: web/dashboard.html")
			http.Error(w, "Archivo dashboard.html no encontrado", http.StatusNotFound)
			return
		}
		log.Printf("✅ Sirviendo: web/dashboard.html")
		http.ServeFile(w, r, "web/dashboard.html")
	})

	// Rutas alternativas sin extensión .html
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Redirigiendo: /register -> /register.html")
		http.Redirect(w, r, "/register.html", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Redirigiendo: /login -> /login.html")
		http.Redirect(w, r, "/login.html", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("📄 Redirigiendo: /dashboard -> /dashboard.html")
		http.Redirect(w, r, "/dashboard.html", http.StatusMovedPermanently)
	})

	// Ruta principal
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// Handler 404 mejorado con información útil
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`<!DOCTYPE html>
<html lang="es">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Página no encontrada - Notificaciones Pro</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: linear-gradient(135deg, #0b0f1a 0%, #101628 60%, #0b0f1a 100%); color: #e6e8ef; margin: 0; padding: 40px; text-align: center; min-height: 100vh; display: flex; flex-direction: column; justify-content: center; }
        .container { max-width: 600px; margin: 0 auto; background: rgba(20, 26, 41, 0.8); padding: 40px; border-radius: 20px; border: 1px solid #1f2942; }
        h1 { color: #ff4757; font-size: 48px; margin-bottom: 20px; }
        p { font-size: 18px; margin-bottom: 30px; color: #9aa4b2; }
        .links { display: grid; gap: 15px; margin-top: 30px; }
        .link { display: inline-block; padding: 12px 20px; background: #4f8cff; color: white; text-decoration: none; border-radius: 10px; font-weight: 600; transition: all 0.3s ease; }
        .link:hover { background: #2e6ae6; transform: translateY(-2px); }
        .link.secondary { background: transparent; border: 1px solid #1f2942; }
    </style>
</head>
<body>
    <div class="container">
        <h1>404</h1>
        <h2>Página no encontrada</h2>
        <p>La página que buscas no existe. Aquí tienes algunas opciones útiles:</p>
        <div class="links">
            <a href="/" class="link">🏠 Ir al Inicio</a>
            <a href="/register.html" class="link">📝 Crear Cuenta</a>
            <a href="/login.html" class="link">🔑 Iniciar Sesión</a>
            <a href="/dashboard.html" class="link secondary">📊 Dashboard</a>
        </div>
        <p style="margin-top: 30px; font-size: 14px;">¿Problemas? Verifica que la URL esté correcta.</p>
    </div>
</body>
</html>`))
			return
		}
		http.ServeFile(w, r, "web/index.html")
	})
	// Servir todos los archivos estáticos desde el directorio web
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("web"))))

	// Handler adicional para archivos CSS, JS, etc.
	fileServer := http.FileServer(http.Dir("web/"))
	mux.Handle("/web/", http.StripPrefix("/web/", fileServer))
	handler := loggingMiddleware(mux)

	log.Println("🚀 Configurando rutas...")

	// Verificar que los archivos HTML existen
	htmlFiles := []string{"web/register.html", "web/login.html", "web/dashboard.html", "web/index.html"}
	for _, file := range htmlFiles {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			log.Printf("❌ ARCHIVO FALTANTE: %s", file)
		} else {
			log.Printf("✅ Encontrado: %s", file)
		}
	}

	log.Println("📍 Rutas configuradas:")
	log.Println("   ✅ /register.html -> web/register.html")
	log.Println("   ✅ /login.html -> web/login.html")
	log.Println("   ✅ /dashboard.html -> web/dashboard.html")
	log.Println("   ✅ /register -> redirige a /register.html")
	log.Println("   ✅ /login -> redirige a /login.html")
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = defaultPort
	}

	log.Printf("🌐 Servidor corriendo en http://localhost:%s", port)
	log.Println("📱 Páginas disponibles:")
	log.Printf("   • Inicio:     http://localhost:%s/", port)
	log.Printf("   • Registro:   http://localhost:%s/register.html", port)
	log.Printf("   • Login:      http://localhost:%s/login.html", port)
	log.Printf("   • Dashboard:  http://localhost:%s/dashboard.html", port)
	log.Println("🔗 API endpoints:")
	log.Printf("   • POST /api/register - Registro de usuario")
	log.Printf("   • POST /api/login    - Inicio de sesión")
	log.Printf("   • POST /api/notify   - Enviar notificación")
	log.Printf("   • GET  /api/notifications/history - Historial")

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("❌ Error al iniciar servidor:", err)
	}
}

// registerHandler maneja el registro de usuarios
func registerHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			log.Println("❌ Intento de registro sin BD disponible")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Base de datos no disponible",
				"message": "Configura MySQL para habilitar el registro de usuarios",
			})
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		if req.Name == "" || req.Email == "" || req.Password == "" {
			http.Error(w, "Required fields: name, email, password", http.StatusBadRequest)
			return
		}
		if !strings.Contains(req.Email, "@") || len(req.Password) < 8 {
			http.Error(w, "Invalid email or password too short (min 8)", http.StatusBadRequest)
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		_, err = db.Exec(
			"INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)",
			req.Name, req.Email, string(hash),
		)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				http.Error(w, "Email already registered", http.StatusConflict)
				return
			}
			log.Printf("Error inserting user: %v", err)
			http.Error(w, "Could not register user", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully"})
	}
}

// loginHandler maneja el login comparando hash seguro
func loginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			log.Println("❌ Intento de login sin BD disponible")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Base de datos no disponible",
				"message": "Configura MySQL para habilitar el inicio de sesión",
			})
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Validaciones
		if req.Email == "" || req.Password == "" {
			http.Error(w, "Campos requeridos: email, password", http.StatusBadRequest)
			return
		}

		// Buscar usuario
		var storedHash string
		err := db.QueryRow("SELECT password_hash FROM users WHERE email = ?", req.Email).Scan(&storedHash)
		if err == sql.ErrNoRows {
			http.Error(w, "Usuario no encontrado", http.StatusUnauthorized)
			return
		} else if err != nil {
			log.Printf("Error al consultar usuario: %v", err)
			http.Error(w, "Error interno", http.StatusInternalServerError)
			return
		}

		// Comparar hash con bcrypt
		if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(req.Password)); err != nil {
			http.Error(w, "Contraseña incorrecta", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Inicio de sesión exitoso"})
	}
}

// notifyHandler maneja el envío de notificación (por ahora solo inserta en DB, puedes agregar envío real de email/SMS)
func notifyHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			log.Printf("⚠️ Notificación simulada (sin BD) - Email: %s", r.FormValue("email"))
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Notificación enviada (modo demo - sin persistencia)",
				"warning": "Los datos no se guardaron. Configura MySQL para persistencia completa",
			})
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		var req NotifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
			return
		}

		// Validaciones
		if req.Email == "" || req.Subject == "" || req.Message == "" {
			http.Error(w, "Campos requeridos: email, subject, message", http.StatusBadRequest)
			return
		}

		// Verificar si el email existe en users (opcional, para robustez)
		var exists int
		err := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", req.Email).Scan(&exists)
		if err != nil || exists == 0 {
			http.Error(w, "Email no registrado", http.StatusBadRequest)
			return
		}

		// Insertar notificación
		_, err = db.Exec("INSERT INTO notifications (user_email, subject, message) VALUES (?, ?, ?)",
			req.Email, req.Subject, req.Message)
		if err != nil {
			log.Printf("Error al insertar notificación: %v", err)
			http.Error(w, "Error al enviar notificación", http.StatusInternalServerError)
			return
		}

		// Aquí podrías agregar envío real de email usando net/smtp o una lib como gomail

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Notificación enviada"})
	}
}

// historyHandler maneja el historial de notificaciones
func historyHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			log.Println("❌ Intento de consultar historial sin BD")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Base de datos no disponible",
				"message": "Configura MySQL para ver el historial de notificaciones",
			})
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		email := r.URL.Query().Get("email")
		if email == "" {
			http.Error(w, "Parámetro requerido: email", http.StatusBadRequest)
			return
		}

		// Query con límite para evitar cargas grandes (robustez)
		rows, err := db.Query("SELECT created_at, subject, message FROM notifications WHERE user_email = ? ORDER BY created_at DESC LIMIT 100", email)
		if err != nil {
			log.Printf("Error al consultar historial: %v", err)
			http.Error(w, "Error al obtener historial", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var notifications []Notification
		for rows.Next() {
			var n Notification
			if err := rows.Scan(&n.TS, &n.Subject, &n.Message); err != nil {
				log.Printf("Error al escanear fila: %v", err)
				http.Error(w, "Error interno", http.StatusInternalServerError)
				return
			}
			notifications = append(notifications, n)
		}

		if err := rows.Err(); err != nil {
			log.Printf("Error en rows: %v", err)
			http.Error(w, "Error interno", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(notifications)
	}
}

// templatesHandler maneja las plantillas de notificaciones
func templatesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			// Devolver plantillas por defecto en modo demo
			defaultTemplates := []map[string]interface{}{
				{
					"id":      1,
					"name":    "Bienvenida",
					"subject": "¡Bienvenido a Notificaciones Pro!",
					"message": "Hola,\n\n¡Bienvenido a nuestra plataforma! Estamos emocionados de tenerte con nosotros.\n\nEmpezar es fácil:\n1. Explora las funcionalidades\n2. Configura tus preferencias\n3. Envía tu primera notificación\n\n¡Gracias por elegirnos!\n\nEl equipo de Notificaciones Pro",
					"type":    "email",
				},
				{
					"id":      2,
					"name":    "Recordatorio",
					"subject": "Recordatorio importante",
					"message": "Hola,\n\nEste es un recordatorio amigable sobre:\n\n[AGREGAR DETALLES DEL RECORDATORIO]\n\nFecha límite: [AGREGAR FECHA]\n\nSi tienes alguna pregunta, no dudes en contactarnos.\n\nSaludos cordiales",
					"type":    "email",
				},
				{
					"id":      3,
					"name":    "Notificación General",
					"subject": "Nueva notificación",
					"message": "Hola,\n\nTenemos una actualización importante para ti:\n\n[AGREGAR CONTENIDO DE LA NOTIFICACIÓN]\n\n¿Necesitas ayuda? Contáctanos en cualquier momento.\n\nGracias por tu atención",
					"type":    "email",
				},
				{
					"id":      4,
					"name":    "Alerta",
					"subject": "Alerta importante - Acción requerida",
					"message": "⚠️ ALERTA IMPORTANTE ⚠️\n\nSe requiere tu atención inmediata para:\n\n[AGREGAR DETALLES DE LA ALERTA]\n\nAcción requerida:\n- [ACCIÓN 1]\n- [ACCIÓN 2]\n\nPor favor, actúa lo antes posible.\n\nEquipo de Soporte",
					"type":    "email",
				},
			}
			json.NewEncoder(w).Encode(defaultTemplates)
			return
		}

		if r.Method == http.MethodGet {
			// Obtener plantillas
			rows, err := db.Query("SELECT id, name, subject_template, message_template, notification_type FROM notification_templates WHERE is_public = TRUE OR user_id IS NULL ORDER BY usage_count DESC LIMIT 20")
			if err != nil {
				http.Error(w, "Error al obtener plantillas", http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			var templates []map[string]interface{}
			for rows.Next() {
				var id int
				var name, subject, message, notificationType string
				if err := rows.Scan(&id, &name, &subject, &message, &notificationType); err != nil {
					continue
				}
				templates = append(templates, map[string]interface{}{
					"id":      id,
					"name":    name,
					"subject": subject,
					"message": message,
					"type":    notificationType,
				})
			}
			json.NewEncoder(w).Encode(templates)
		} else {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}
}

// statsHandler maneja las estadísticas del usuario
func statsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		email := r.URL.Query().Get("email")
		if email == "" {
			http.Error(w, "Email requerido", http.StatusBadRequest)
			return
		}

		if db == nil {
			// Estadísticas demo
			demoStats := map[string]interface{}{
				"total_notifications": 0,
				"today_notifications": 0,
				"success_rate":       100,
				"total_sent":         0,
				"total_delivered":    0,
				"total_failed":       0,
			}
			json.NewEncoder(w).Encode(demoStats)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Obtener estadísticas reales
		var totalNotifications, todayNotifications, totalSent, totalDelivered, totalFailed int

		// Total de notificaciones
		err := db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_email = ?", email).Scan(&totalNotifications)
		if err != nil {
			totalNotifications = 0
		}

		// Notificaciones de hoy
		err = db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_email = ? AND DATE(created_at) = CURDATE()", email).Scan(&todayNotifications)
		if err != nil {
			todayNotifications = 0
		}

		// Estadísticas por estado
		err = db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_email = ? AND status = 'sent'", email).Scan(&totalSent)
		if err != nil {
			totalSent = 0
		}

		err = db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_email = ? AND status = 'delivered'", email).Scan(&totalDelivered)
		if err != nil {
			totalDelivered = 0
		}

		err = db.QueryRow("SELECT COUNT(*) FROM notifications WHERE user_email = ? AND status = 'failed'", email).Scan(&totalFailed)
		if err != nil {
			totalFailed = 0
		}

		// Calcular tasa de éxito
		successRate := 100.0
		if totalNotifications > 0 {
			successRate = float64(totalSent+totalDelivered) / float64(totalNotifications) * 100
		}

		stats := map[string]interface{}{
			"total_notifications": totalNotifications,
			"today_notifications": todayNotifications,
			"success_rate":       int(successRate),
			"total_sent":         totalSent,
			"total_delivered":    totalDelivered,
			"total_failed":       totalFailed,
		}

		json.NewEncoder(w).Encode(stats)
	}
}

// contactsHandler maneja los contactos del usuario
func contactsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if db == nil {
			// Devolver contactos demo vacíos
			json.NewEncoder(w).Encode([]map[string]interface{}{})
			return
		}

		email := r.URL.Query().Get("email")
		if email == "" {
			http.Error(w, "Email requerido", http.StatusBadRequest)
			return
		}

		if r.Method == http.MethodGet {
			// Obtener contactos únicos basados en notificaciones enviadas
			rows, err := db.Query(`
				SELECT DISTINCT recipient_email, COUNT(*) as total_sent,
				       MAX(created_at) as last_contacted
				FROM notifications
				WHERE user_email = ?
				GROUP BY recipient_email
				ORDER BY last_contacted DESC
				LIMIT 50`, email)
			if err != nil {
				http.Error(w, "Error al obtener contactos", http.StatusInternalServerError)
				return
			}
			defer rows.Close()

			var contacts []map[string]interface{}
			for rows.Next() {
				var recipientEmail, lastContacted string
				var totalSent int
				if err := rows.Scan(&recipientEmail, &totalSent, &lastContacted); err != nil {
					continue
				}
				contacts = append(contacts, map[string]interface{}{
					"email":          recipientEmail,
					"name":           recipientEmail, // Por ahora usar el email como nombre
					"total_sent":     totalSent,
					"last_contacted": lastContacted,
					"status":         "active",
				})
			}
			json.NewEncoder(w).Encode(contacts)
		} else {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	}
}

// serveHTMLFile crea un handler para servir archivos HTML con manejo de errores
func serveHTMLFile(filePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Verificar si el archivo existe
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			log.Printf("❌ Archivo no encontrado: %s", filePath)
			http.Error(w, "Página no encontrada", http.StatusNotFound)
			return
		}

		// Establecer headers apropiados
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")

		// Servir el archivo
		http.ServeFile(w, r, filePath)
		log.Printf("✅ Servido: %s para %s", filePath, r.RemoteAddr)
	}
}
