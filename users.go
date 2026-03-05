package main

import "github.com/gin-gonic/gin"

type User struct {
	UserID    int    `json:"user_id"`
	RoleID    int    `json:"role_id"`
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	Token     string `json:"token"`
}

func CreateUser(c *gin.Context) {

	var user User
	c.BindJSON(&user)

	query := `INSERT INTO users (role_id, name, birth_date, address, phone, token, created_at)
			  VALUES (?, ?, ?, ?, ?, ?, NOW())
`

	result, err := DB.Exec(query,
		user.RoleID,
		user.Name,
		user.BirthDate,
		user.Address,
		user.Phone,
		user.Token,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	rows, _ := result.RowsAffected()

	c.JSON(200, gin.H{
		"message": "user created",
		"rows":    rows,
	})
}

func GetUsers(c *gin.Context) {

	rows, err := DB.Query("SELECT * FROM users")

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	defer rows.Close()

	users := []User{}

	for rows.Next() {

		var u User

		rows.Scan(
			&u.UserID,
			&u.RoleID,
			&u.Name,
			&u.BirthDate,
			&u.Address,
			&u.Phone,
			&u.Token,
		)

		users = append(users, u)
	}

	c.JSON(200, users)
}
