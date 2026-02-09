-- Database: notificaciones_pro
-- Versión extendida con tablas adicionales para funcionalidades completas
-- Ejecutar como root: mysql -u root -p < database_extended.sql

-- Crear la base de datos
CREATE DATABASE IF NOT EXISTS notificaciones_pro CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Crear el usuario con una contraseña segura
DROP USER IF EXISTS 'notificaciones'@'localhost';
CREATE USER 'notificaciones'@'localhost' IDENTIFIED BY 'password123';

-- Otorgar permisos completos al usuario sobre la base de datos
GRANT ALL PRIVILEGES ON notificaciones_pro.* TO 'notificaciones'@'localhost';
FLUSH PRIVILEGES;

-- Usar la base de datos
USE notificaciones_pro;

-- =============================================
-- TABLA DE USUARIOS
-- =============================================
CREATE TABLE IF NOT EXISTS users (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(120) NOT NULL,
  email VARCHAR(190) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  is_active BOOLEAN DEFAULT TRUE,
  email_verified BOOLEAN DEFAULT FALSE,
  verification_token VARCHAR(255) NULL,
  reset_token VARCHAR(255) NULL,
  reset_token_expires TIMESTAMP NULL,
  last_login TIMESTAMP NULL,
  login_attempts INT DEFAULT 0,
  locked_until TIMESTAMP NULL,
  preferences JSON NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  INDEX idx_users_email (email),
  INDEX idx_users_verification_token (verification_token),
  INDEX idx_users_reset_token (reset_token)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE NOTIFICACIONES
-- =============================================
CREATE TABLE IF NOT EXISTS notifications (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NULL,
  user_email VARCHAR(190) NOT NULL,
  recipient_email VARCHAR(190) NOT NULL,
  subject VARCHAR(500) NOT NULL,
  message TEXT NOT NULL,
  message_html TEXT NULL,
  notification_type ENUM('email', 'sms', 'push', 'webhook') DEFAULT 'email',
  status ENUM('pending', 'sent', 'delivered', 'failed', 'bounced') DEFAULT 'pending',
  priority ENUM('low', 'normal', 'high', 'urgent') DEFAULT 'normal',
  scheduled_at TIMESTAMP NULL,
  sent_at TIMESTAMP NULL,
  delivered_at TIMESTAMP NULL,
  failed_at TIMESTAMP NULL,
  failure_reason TEXT NULL,
  retry_count INT DEFAULT 0,
  max_retries INT DEFAULT 3,
  template_id BIGINT NULL,
  metadata JSON NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
  FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL,
  INDEX idx_notifications_user_email (user_email),
  INDEX idx_notifications_recipient (recipient_email),
  INDEX idx_notifications_status (status),
  INDEX idx_notifications_type (notification_type),
  INDEX idx_notifications_created (created_at),
  INDEX idx_notifications_scheduled (scheduled_at),
  INDEX idx_notifications_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE PLANTILLAS DE NOTIFICACIONES
-- =============================================
CREATE TABLE IF NOT EXISTS notification_templates (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NULL,
  name VARCHAR(200) NOT NULL,
  description TEXT NULL,
  subject_template VARCHAR(500) NOT NULL,
  message_template TEXT NOT NULL,
  html_template TEXT NULL,
  notification_type ENUM('email', 'sms', 'push', 'webhook') DEFAULT 'email',
  is_public BOOLEAN DEFAULT FALSE,
  is_active BOOLEAN DEFAULT TRUE,
  category VARCHAR(100) NULL,
  tags JSON NULL,
  variables JSON NULL COMMENT 'Variables disponibles en la plantilla',
  usage_count INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  INDEX idx_templates_user_id (user_id),
  INDEX idx_templates_type (notification_type),
  INDEX idx_templates_category (category),
  INDEX idx_templates_public (is_public),
  INDEX idx_templates_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE CONTACTOS/DESTINATARIOS
-- =============================================
CREATE TABLE IF NOT EXISTS contacts (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(200) NOT NULL,
  email VARCHAR(190) NOT NULL,
  phone VARCHAR(20) NULL,
  status ENUM('active', 'inactive', 'bounced', 'unsubscribed') DEFAULT 'active',
  tags JSON NULL,
  custom_fields JSON NULL,
  last_contacted TIMESTAMP NULL,
  total_sent INT DEFAULT 0,
  total_opened INT DEFAULT 0,
  total_clicked INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  UNIQUE KEY unique_user_email (user_id, email),
  INDEX idx_contacts_user_id (user_id),
  INDEX idx_contacts_email (email),
  INDEX idx_contacts_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE GRUPOS DE CONTACTOS
-- =============================================
CREATE TABLE IF NOT EXISTS contact_groups (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(200) NOT NULL,
  description TEXT NULL,
  is_active BOOLEAN DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  UNIQUE KEY unique_user_group_name (user_id, name),
  INDEX idx_groups_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE RELACIÓN CONTACTOS-GRUPOS
-- =============================================
CREATE TABLE IF NOT EXISTS contact_group_members (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  group_id BIGINT NOT NULL,
  contact_id BIGINT NOT NULL,
  added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

  FOREIGN KEY (group_id) REFERENCES contact_groups(id) ON DELETE CASCADE,
  FOREIGN KEY (contact_id) REFERENCES contacts(id) ON DELETE CASCADE,
  UNIQUE KEY unique_group_contact (group_id, contact_id),
  INDEX idx_members_group_id (group_id),
  INDEX idx_members_contact_id (contact_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE CAMPAÑAS
-- =============================================
CREATE TABLE IF NOT EXISTS campaigns (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  name VARCHAR(200) NOT NULL,
  description TEXT NULL,
  template_id BIGINT NULL,
  status ENUM('draft', 'scheduled', 'sending', 'sent', 'paused', 'cancelled') DEFAULT 'draft',
  scheduled_at TIMESTAMP NULL,
  started_at TIMESTAMP NULL,
  completed_at TIMESTAMP NULL,
  total_recipients INT DEFAULT 0,
  total_sent INT DEFAULT 0,
  total_delivered INT DEFAULT 0,
  total_failed INT DEFAULT 0,
  total_opened INT DEFAULT 0,
  total_clicked INT DEFAULT 0,
  settings JSON NULL COMMENT 'Configuraciones de la campaña',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL,
  INDEX idx_campaigns_user_id (user_id),
  INDEX idx_campaigns_status (status),
  INDEX idx_campaigns_scheduled (scheduled_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE DESTINATARIOS DE CAMPAÑAS
-- =============================================
CREATE TABLE IF NOT EXISTS campaign_recipients (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  campaign_id BIGINT NOT NULL,
  contact_id BIGINT NULL,
  email VARCHAR(190) NOT NULL,
  name VARCHAR(200) NULL,
  status ENUM('pending', 'sent', 'delivered', 'failed', 'opened', 'clicked') DEFAULT 'pending',
  sent_at TIMESTAMP NULL,
  delivered_at TIMESTAMP NULL,
  opened_at TIMESTAMP NULL,
  clicked_at TIMESTAMP NULL,
  failed_reason TEXT NULL,
  custom_data JSON NULL,

  FOREIGN KEY (campaign_id) REFERENCES campaigns(id) ON DELETE CASCADE,
  FOREIGN KEY (contact_id) REFERENCES contacts(id) ON DELETE SET NULL,
  INDEX idx_recipients_campaign_id (campaign_id),
  INDEX idx_recipients_status (status),
  INDEX idx_recipients_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE CONFIGURACIÓN DE USUARIO
-- =============================================
CREATE TABLE IF NOT EXISTS user_settings (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  setting_key VARCHAR(100) NOT NULL,
  setting_value TEXT NULL,
  setting_type ENUM('string', 'number', 'boolean', 'json') DEFAULT 'string',
  is_encrypted BOOLEAN DEFAULT FALSE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  UNIQUE KEY unique_user_setting (user_id, setting_key),
  INDEX idx_settings_user_id (user_id),
  INDEX idx_settings_key (setting_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE LOGS DE ACTIVIDAD
-- =============================================
CREATE TABLE IF NOT EXISTS activity_logs (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NULL,
  action VARCHAR(100) NOT NULL,
  entity_type VARCHAR(50) NULL COMMENT 'notification, template, contact, etc.',
  entity_id BIGINT NULL,
  description TEXT NULL,
  ip_address VARCHAR(45) NULL,
  user_agent TEXT NULL,
  metadata JSON NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL,
  INDEX idx_logs_user_id (user_id),
  INDEX idx_logs_action (action),
  INDEX idx_logs_entity (entity_type, entity_id),
  INDEX idx_logs_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- TABLA DE ESTADÍSTICAS DIARIAS
-- =============================================
CREATE TABLE IF NOT EXISTS daily_stats (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT NOT NULL,
  stat_date DATE NOT NULL,
  notifications_sent INT DEFAULT 0,
  notifications_delivered INT DEFAULT 0,
  notifications_failed INT DEFAULT 0,
  notifications_opened INT DEFAULT 0,
  notifications_clicked INT DEFAULT 0,
  unique_recipients INT DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  UNIQUE KEY unique_user_date (user_id, stat_date),
  INDEX idx_stats_user_id (user_id),
  INDEX idx_stats_date (stat_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- =============================================
-- INSERTAR PLANTILLAS POR DEFECTO
-- =============================================
INSERT INTO notification_templates (user_id, name, description, subject_template, message_template, notification_type, is_public, category, variables) VALUES
(NULL, 'Bienvenida', 'Plantilla de bienvenida para nuevos usuarios', '¡Bienvenido a {{app_name}}!',
'Hola {{name}},\n\n¡Bienvenido a {{app_name}}! Estamos emocionados de tenerte con nosotros.\n\nEmpezar es fácil:\n1. Explora las funcionalidades\n2. Configura tus preferencias\n3. Envía tu primera notificación\n\n¡Gracias por elegirnos!\n\nEl equipo de {{app_name}}',
'email', TRUE, 'welcome', '["name", "app_name"]'),

(NULL, 'Recordatorio', 'Plantilla para recordatorios generales', 'Recordatorio: {{subject}}',
'Hola {{name}},\n\nEste es un recordatorio amigable sobre:\n\n{{reminder_text}}\n\nFecha límite: {{due_date}}\n\nSi tienes alguna pregunta, no dudes en contactarnos.\n\nSaludos cordiales',
'email', TRUE, 'reminder', '["name", "subject", "reminder_text", "due_date"]'),

(NULL, 'Notificación General', 'Plantilla para notificaciones generales', '{{subject}}',
'Hola {{name}},\n\nTenemos una actualización importante para ti:\n\n{{message_content}}\n\n¿Necesitas ayuda? Contáctanos en cualquier momento.\n\nGracias por tu atención',
'email', TRUE, 'notification', '["name", "subject", "message_content"]'),

(NULL, 'Alerta Importante', 'Plantilla para alertas urgentes', '⚠️ ALERTA: {{alert_title}}',
'⚠️ ALERTA IMPORTANTE ⚠️\n\nSe requiere tu atención inmediata para:\n\n{{alert_description}}\n\nAcción requerida:\n{{required_actions}}\n\nPor favor, actúa lo antes posible.\n\nEquipo de Soporte',
'email', TRUE, 'alert', '["alert_title", "alert_description", "required_actions"]'),

(NULL, 'Confirmación', 'Plantilla para confirmaciones', 'Confirmación: {{action}}',
'Hola {{name}},\n\nEste mensaje confirma que has realizado la siguiente acción:\n\n{{action_description}}\n\nDetalles:\n- Fecha: {{date}}\n- Hora: {{time}}\n- ID de referencia: {{reference_id}}\n\nSi no realizaste esta acción, contáctanos inmediatamente.\n\nSaludos',
'email', TRUE, 'confirmation', '["name", "action", "action_description", "date", "time", "reference_id"]');

-- =============================================
-- INSERTAR CONFIGURACIONES POR DEFECTO
-- =============================================
INSERT INTO user_settings (user_id, setting_key, setting_value, setting_type) VALUES
-- Configuraciones globales por defecto (user_id = NULL para configuraciones del sistema)
(NULL, 'app_name', 'Notificaciones Pro', 'string'),
(NULL, 'max_notifications_per_hour', '100', 'number'),
(NULL, 'max_notifications_per_day', '1000', 'number'),
(NULL, 'default_timezone', 'America/Bogota', 'string'),
(NULL, 'enable_email_tracking', 'true', 'boolean'),
(NULL, 'enable_click_tracking', 'true', 'boolean');

-- =============================================
-- VISTAS ÚTILES
-- =============================================

-- Vista de estadísticas de usuario
CREATE VIEW user_notification_stats AS
SELECT
    u.id as user_id,
    u.name,
    u.email,
    COUNT(n.id) as total_notifications,
    COUNT(CASE WHEN n.status = 'sent' THEN 1 END) as sent_notifications,
    COUNT(CASE WHEN n.status = 'delivered' THEN 1 END) as delivered_notifications,
    COUNT(CASE WHEN n.status = 'failed' THEN 1 END) as failed_notifications,
    COUNT(CASE WHEN DATE(n.created_at) = CURDATE() THEN 1 END) as today_notifications
FROM users u
LEFT JOIN notifications n ON u.id = n.user_id
GROUP BY u.id, u.name, u.email;

-- Vista de notificaciones recientes
CREATE VIEW recent_notifications AS
SELECT
    n.id,
    n.user_email,
    n.recipient_email,
    n.subject,
    LEFT(n.message, 100) as message_preview,
    n.notification_type,
    n.status,
    n.created_at,
    u.name as user_name
FROM notifications n
LEFT JOIN users u ON n.user_id = u.id
ORDER BY n.created_at DESC
LIMIT 50;

-- =============================================
-- PROCEDIMIENTOS ALMACENADOS
-- =============================================

DELIMITER //

-- Procedimiento para limpiar notificaciones antiguas
CREATE PROCEDURE CleanOldNotifications(IN days_to_keep INT)
BEGIN
    DELETE FROM notifications
    WHERE created_at < DATE_SUB(NOW(), INTERVAL days_to_keep DAY)
    AND status IN ('sent', 'delivered', 'failed');
END //

-- Procedimiento para actualizar estadísticas diarias
CREATE PROCEDURE UpdateDailyStats(IN target_date DATE)
BEGIN
    INSERT INTO daily_stats (user_id, stat_date, notifications_sent, notifications_delivered, notifications_failed)
    SELECT
        user_id,
        DATE(created_at) as stat_date,
        COUNT(CASE WHEN status = 'sent' THEN 1 END) as sent,
        COUNT(CASE WHEN status = 'delivered' THEN 1 END) as delivered,
        COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed
    FROM notifications
    WHERE DATE(created_at) = target_date
    AND user_id IS NOT NULL
    GROUP BY user_id, DATE(created_at)
    ON DUPLICATE KEY UPDATE
        notifications_sent = VALUES(notifications_sent),
        notifications_delivered = VALUES(notifications_delivered),
        notifications_failed = VALUES(notifications_failed),
        updated_at = CURRENT_TIMESTAMP;
END //

DELIMITER ;

-- =============================================
-- TRIGGERS
-- =============================================

DELIMITER //

-- Trigger para actualizar contador de uso de plantillas
CREATE TRIGGER update_template_usage
    AFTER INSERT ON notifications
    FOR EACH ROW
BEGIN
    IF NEW.template_id IS NOT NULL THEN
        UPDATE notification_templates
        SET usage_count = usage_count + 1
        WHERE id = NEW.template_id;
    END IF;
END //

-- Trigger para registrar actividad de login
CREATE TRIGGER log_user_login
    AFTER UPDATE ON users
    FOR EACH ROW
BEGIN
    IF NEW.last_login != OLD.last_login THEN
        INSERT INTO activity_logs (user_id, action, description, created_at)
        VALUES (NEW.id, 'login', 'Usuario inició sesión', NEW.last_login);
    END IF;
END //

DELIMITER ;

-- =============================================
-- ÍNDICES ADICIONALES PARA RENDIMIENTO
-- =============================================

-- Índices para consultas de dashboard
CREATE INDEX idx_notifications_dashboard ON notifications(user_id, created_at DESC, status);
CREATE INDEX idx_notifications_recent ON notifications(created_at DESC, status);
CREATE INDEX idx_templates_popular ON notification_templates(usage_count DESC, is_public);

-- =============================================
-- CONFIGURACIÓN FINAL
-- =============================================

-- Configurar zona horaria
SET time_zone = '+00:00';

-- Mostrar confirmación
SELECT 'Base de datos extendida configurada exitosamente' as status;
SELECT 'Tablas creadas:' as info;
SHOW TABLES;

-- Mostrar plantillas creadas
SELECT 'Plantillas por defecto creadas:' as info;
SELECT name, category, notification_type FROM notification_templates WHERE is_public = TRUE;
