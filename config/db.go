package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func ConnectDB() {
	log.Println("🔗 Intentando cargar configuración de base de datos...")

	// Cargar .env
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ No se encontró archivo .env, usando variables del sistema")
	}

	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	// Validación básica - permitir modo sin BD si no hay configuración
	if user == "" || pass == "" || host == "" || port == "" || name == "" {
		log.Println("⚠️ Variables de entorno de BD no configuradas")
		log.Println("")
		log.Println("💡 Para habilitar la base de datos:")
		log.Println("   1. Instala MySQL/XAMPP")
		log.Println("   2. Crea un archivo .env con:")
		log.Println("      DB_USER=root")
		log.Println("      DB_PASS=tu_password")
		log.Println("      DB_HOST=localhost")
		log.Println("      DB_PORT=3306")
		log.Println("      DB_NAME=notificaciones_pro")
		log.Println("   3. Ejecuta: mysql -u root -p < setup_database.sql")
		log.Println("")
		log.Println("🔄 El servidor funcionará en modo DEMO (sin persistencia)")
		DB = nil
		return
	}

	// Valores por defecto si no están configurados
	if host == "" {
		host = "localhost"
	}
	if port == "" {
		port = "3306"
	}

	// Construir DSN correctamente
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&timeout=10s",
		user, pass, host, port, name)

	log.Printf("🔗 Intentando conectar a MySQL: %s@%s:%s/%s", user, host, port, name)

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Printf("❌ Error abriendo conexión: %v", err)
		log.Println("")
		log.Println("💡 Verifica que MySQL esté instalado y corriendo")
		log.Println("💡 Si usas XAMPP: inicia Apache y MySQL")
		log.Println("💡 Si usas MySQL Server: verifica el servicio en Windows")
		log.Println("")
		log.Println("🔄 Continuando en modo DEMO...")
		DB = nil
		return
	}

	// Configurar pool de conexiones
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(25)
	DB.SetConnMaxLifetime(5 * time.Minute)

	// Probar la conexión
	if err = DB.Ping(); err != nil {
		log.Printf("❌ Error conectando a la base de datos: %v", err)
		log.Println("")
		log.Println("💡 Posibles soluciones:")
		log.Println("   1. Verifica que MySQL esté corriendo")
		log.Println("   2. Verifica usuario y contraseña en .env")
		log.Println("   3. Ejecuta: mysql -u root -p < setup_database.sql")
		log.Println("   4. Si usas XAMPP: DB_USER=root, DB_PASS= (vacío)")
		log.Println("   5. Si el puerto es diferente, ajusta DB_PORT en .env")
		log.Println("")
		log.Println("🔄 Continuando en modo DEMO...")
		DB = nil
		return
	}

	log.Println("✅ Conectado correctamente a MySQL")

	// Verificar que las tablas existen
	if err = verifyTables(); err != nil {
		log.Printf("⚠️ Advertencia: %v", err)
		log.Println("💡 Ejecuta: mysql -u root -p < setup_database.sql")
	}
}

// verifyTables verifica que las tablas necesarias existan
func verifyTables() error {
	if DB == nil {
		return fmt.Errorf("no hay conexión a BD")
	}

	tables := []string{"users", "notifications"}
	for _, table := range tables {
		var exists int
		query := fmt.Sprintf("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = ? AND table_name = ?")
		err := DB.QueryRow(query, os.Getenv("DB_NAME"), table).Scan(&exists)
		if err != nil {
			return fmt.Errorf("error verificando tabla %s: %v", table, err)
		}
		if exists == 0 {
			return fmt.Errorf("tabla '%s' no existe", table)
		}
	}

	log.Println("✅ Todas las tablas verificadas correctamente")
	return nil
}
