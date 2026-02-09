<<<<<<< HEAD
# Notificaciones Pro

Sistema profesional de notificaciones desarrollado en Go con arquitectura limpia.

## 🚀 Características

- **Multicanal**: Soporte para correo, SMS, push y webhooks
- **Arquitectura limpia**: Separación de responsabilidades
- **Base de datos MySQL**: Persistencia de usuarios y notificaciones
- **API REST**: Endpoints para registro, login y envío de notificaciones
- **Frontend integrado**: Interfaz web moderna y responsiva
- **Modo demo**: Funciona sin base de datos para pruebas rápidas

## 📋 Requisitos

- Go 1.24 o superior
- MySQL 8.0 o superior (opcional para modo demo)
- Navegador web moderno

## 🔧 Instalación

### Opción 1: Con MySQL (Funcionalidad completa)

#### 1. Instalar MySQL

**Windows:**
- Descargar MySQL: https://dev.mysql.com/downloads/installer/
- O usar XAMPP: https://www.apachefriends.org/

**Configuración XAMPP:**
- Instalar XAMPP
- Iniciar Apache y MySQL desde el panel de control

#### 2. Configurar la base de datos

```bash
# Si usas MySQL directo
mysql -u root -p < setup_database.sql

# Si usas XAMPP, ejecuta el contenido de setup_database.sql en phpMyAdmin
```

#### 3. Configurar variables de entorno

Crea un archivo `.env` en la raíz del proyecto:

```env
# Para MySQL directo
DB_USER=notificaciones
DB_PASS=password123
DB_HOST=localhost
DB_PORT=3306
DB_NAME=notificaciones_pro

# Para XAMPP (más común)
DB_USER=root
DB_PASS=
DB_HOST=localhost
DB_PORT=3306
DB_NAME=notificaciones_pro
```

### Opción 2: Modo Demo (Sin base de datos)

No necesitas configurar nada. La aplicación funcionará en modo demo.

## 🚀 Ejecutar la aplicación

```bash
# Clonar o descargar el proyecto
cd notificaciones_pro

# Instalar dependencias
go mod tidy

# Ejecutar
go run main.go
```

La aplicación estará disponible en: http://localhost:8080

## 📱 Uso

### Interfaz Web

1. **Registro**: Crea una cuenta nueva
2. **Login**: Inicia sesión con tu cuenta
3. **Enviar notificación**: Envía notificaciones a usuarios registrados
4. **Dashboard**: Ve tu historial de notificaciones

### API Endpoints

#### Registro de usuario
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Juan Pérez","email":"juan@email.com","password":"password123"}'
```

#### Inicio de sesión
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"juan@email.com","password":"password123"}'
```

#### Enviar notificación
```bash
curl -X POST http://localhost:8080/api/notify \
  -H "Content-Type: application/json" \
  -d '{"email":"juan@email.com","subject":"Bienvenido","message":"Mensaje de prueba"}'
```

#### Consultar historial
```bash
curl "http://localhost:8080/api/notifications/history?email=juan@email.com"
```

## 🗂️ Estructura del proyecto

```
notificaciones_pro/
├── main.go                     # Servidor principal y handlers
├── go.mod                      # Dependencias de Go
├── go.sum                      # Checksums de dependencias
├── setup_database.sql          # Script de configuración de BD
├── env_example.txt            # Ejemplo de configuración
├── config/
│   ├── db.go                  # Configuración de base de datos
│   └── notificaciones_pro.sql # Schema de base de datos
├── internal/
│   ├── models/                # Modelos de datos
│   ├── handlers/              # Controladores HTTP
│   └── repositories/          # Acceso a datos
│       └── repository.go      # Repositorio principal
└── web/
    └── index.html             # Frontend completo
```

## 🔧 Configuración

### Variables de entorno (.env)

| Variable | Descripción | Ejemplo |
|----------|-------------|---------|
| `DB_USER` | Usuario de MySQL | `root` o `notificaciones` |
| `DB_PASS` | Contraseña de MySQL | `password123` o vacío |
| `DB_HOST` | Host de MySQL | `localhost` |
| `DB_PORT` | Puerto de MySQL | `3306` |
| `DB_NAME` | Nombre de la base de datos | `notificaciones_pro` |
| `SERVER_PORT` | Puerto del servidor | `8080` |

### Configuraciones comunes

**XAMPP:**
```env
DB_USER=root
DB_PASS=
DB_HOST=localhost
DB_PORT=3306
DB_NAME=notificaciones_pro
```

**MySQL Server instalado:**
```env
DB_USER=notificaciones
DB_PASS=password123
DB_HOST=localhost
DB_PORT=3306
DB_NAME=notificaciones_pro
```

## 🐛 Solución de problemas

### Error: "No se puede establecer una conexión"
- **Causa**: MySQL no está corriendo
- **Solución**: 
  - XAMPP: Iniciar MySQL desde el panel
  - MySQL Server: Verificar servicio en Windows
  - O usar modo demo (sin .env)

### Error: "Access denied for user"
- **Causa**: Credenciales incorrectas en .env
- **Solución**: Verificar usuario y contraseña en .env

### Error: "Tabla no existe"
- **Causa**: Base de datos no configurada
- **Solución**: Ejecutar `mysql -u root -p < setup_database.sql`

### La aplicación funciona pero no guarda datos
- **Causa**: Está en modo demo (sin BD)
- **Solución**: Configurar MySQL y archivo .env

## 🔒 Seguridad

- Contraseñas hasheadas con bcrypt
- Validación de entrada en todos los endpoints
- Manejo seguro de errores
- Conexiones de BD con timeout
- Middleware de logging y recuperación de pánico

## 🚀 Desarrollo

### Agregar nuevas funcionalidades

1. **Nuevos endpoints**: Agregar en `main.go`
2. **Nuevos modelos**: Crear en `internal/models/`
3. **Nuevas consultas**: Agregar en `internal/repositories/`
4. **Frontend**: Modificar `web/index.html`

### Testing

```bash
# Ejecutar tests (cuando se implementen)
go test ./...

# Compilar
go build

# Generar binario
go build -o notificaciones_pro.exe
```

## 📄 Licencia

Proyecto educativo - Uso libre para aprendizaje y desarrollo.

## 👨‍💻 Contacto

Para soporte o preguntas, consulta la documentación o revisa los logs de la aplicación.
=======
# notificaciones_pro
Envío de notificaciones
>>>>>>> dc594b9a56bf131485ce7d3b929eadd23371c0b2
