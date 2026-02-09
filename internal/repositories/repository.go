package repositories

import "database/sql"

type Repo struct {
	DB *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{DB: db}
}

func (r *Repo) CreateUser(name, email, passwordHash string) error {
	_, err := r.DB.Exec(`INSERT INTO users (name,email,password_hash) VALUES (?,?,?)`, name, email, passwordHash)
	return err
}

func (r *Repo) GetUserByEmail(email string) (name, passwordHash, salt string, err error) {
	err = r.DB.QueryRow(`SELECT name,password_hash,salt FROM users WHERE email=?`, email).Scan(&name, &passwordHash, &salt)
	return
}

func (r *Repo) ListUsers() ([]map[string]string, error) {
	rows, err := r.DB.Query(`SELECT name,email FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]string
	for rows.Next() {
		var name, email string
		if err := rows.Scan(&name, &email); err != nil {
			return nil, err
		}
		out = append(out, map[string]string{"name": name, "email": email})
	}
	return out, rows.Err()
}

type NotificationRecord struct {
	Email     string
	Subject   string
	Message   string
	CreatedAt string
}

func (r *Repo) CreateNotification(email, subject, message string) error {
	_, err := r.DB.Exec(`INSERT INTO notifications (user_email,subject,message) VALUES (?,?,?)`, email, subject, message)
	return err
}

func (r *Repo) ListNotificationsByEmail(email string) ([]NotificationRecord, error) {
	rows, err := r.DB.Query(`SELECT user_email,subject,message,created_at FROM notifications WHERE user_email=? ORDER BY created_at DESC`, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NotificationRecord
	for rows.Next() {
		var n NotificationRecord
		if err := rows.Scan(&n.Email, &n.Subject, &n.Message, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
