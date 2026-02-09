@echo off
echo ================================================
echo    INSTALADOR DE NOTIFICACIONES PRO
echo ================================================
echo.

:: Verificar si Go está instalado
go version >nul 2>&1
if errorlevel 1 (
    echo ❌ Go no está instalado
    echo 💡 Instala Go desde: https://golang.org/dl/
    pause
    exit /b 1
)

echo ✅ Go encontrado
go version

echo.
echo ================================================
echo    PASO 1: INSTALANDO DEPENDENCIAS
echo ================================================
echo Descargando módulos de Go...
go mod tidy
if errorlevel 1 (
    echo ❌ Error instalando dependencias
    pause
    exit /b 1
)
echo ✅ Dependencias instaladas

echo.
echo ================================================
echo    PASO 2: CONFIGURACIÓN DE BASE DE DATOS
echo ================================================
echo.
echo ¿Tienes MySQL instalado? (s/n)
set /p mysql_choice="Respuesta: "

if /i "%mysql_choice%"=="s" (
    echo.
    echo Configurando MySQL...
    echo.
    echo Selecciona tu configuración:
    echo 1. XAMPP (usuario: root, sin contraseña)
    echo 2. MySQL Server (crear usuario personalizado)
    echo 3. Configuración manual
    set /p db_choice="Selecciona (1/2/3): "

    if "%db_choice%"=="1" (
        echo Creando .env para XAMPP...
        (
        echo DB_USER=root
        echo DB_PASS=
        echo DB_HOST=localhost
        echo DB_PORT=3306
        echo DB_NAME=notificaciones_pro
        echo SERVER_PORT=8080
        ) > .env
        echo ✅ Archivo .env creado para XAMPP
        echo.
        echo 💡 IMPORTANTE: Inicia Apache y MySQL en XAMPP antes de continuar
        echo 💡 Luego ve a phpMyAdmin y ejecuta el contenido de setup_database.sql
    ) else if "%db_choice%"=="2" (
        echo Creando .env para MySQL Server...
        (
        echo DB_USER=notificaciones
        echo DB_PASS=password123
        echo DB_HOST=localhost
        echo DB_PORT=3306
        echo DB_NAME=notificaciones_pro
        echo SERVER_PORT=8080
        ) > .env
        echo ✅ Archivo .env creado para MySQL Server
        echo.
        echo 💡 IMPORTANTE: Ejecuta este comando en MySQL:
        echo    mysql -u root -p ^< setup_database.sql
    ) else (
        echo Copia env_example.txt a .env y configura manualmente
        echo Ve env_example.txt para ejemplos de configuración
    )
) else (
    echo ⚠️ Sin MySQL - La aplicación funcionará en modo DEMO
    echo 💡 Los datos no se guardarán permanentemente
    echo 💡 Para funcionalidad completa, instala MySQL o XAMPP
)

echo.
echo ================================================
echo    PASO 3: COMPILANDO APLICACIÓN
echo ================================================
echo Compilando...
go build -o notificaciones_pro.exe
if errorlevel 1 (
    echo ❌ Error compilando la aplicación
    pause
    exit /b 1
)
echo ✅ Aplicación compilada exitosamente

echo.
echo ================================================
echo    ✅ INSTALACIÓN COMPLETADA
echo ================================================
echo.
echo Para ejecutar la aplicación:
echo   1. Método 1: go run main.go
echo   2. Método 2: notificaciones_pro.exe
echo.
echo La aplicación estará disponible en: http://localhost:8080
echo.
echo 📋 Funcionalidades:
echo   - Registro de usuarios
echo   - Inicio de sesión
echo   - Envío de notificaciones
echo   - Historial de notificaciones
echo.
if /i "%mysql_choice%"=="s" (
    echo 💡 Con MySQL: Funcionalidad completa con persistencia
) else (
    echo 💡 Modo DEMO: Sin persistencia de datos
)
echo.
echo ¿Quieres iniciar la aplicación ahora? (s/n)
set /p start_choice="Respuesta: "

if /i "%start_choice%"=="s" (
    echo.
    echo 🚀 Iniciando Notificaciones Pro...
    echo 📱 Abre http://localhost:8080 en tu navegador
    echo 🛑 Presiona Ctrl+C para detener el servidor
    echo.
    go run main.go
) else (
    echo.
    echo 👋 Para iniciar más tarde, ejecuta: go run main.go
    echo 🌐 Luego abre: http://localhost:8080
)

pause
