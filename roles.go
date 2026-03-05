package main

import "github.com/gin-gonic/gin"

type Role struct {
	RoleID   int    `json:"role_id"`
	RoleName string `json:"role_name"`
}

func CreateRole(c *gin.Context) {

	var role Role
	c.BindJSON(&role)

	query := "INSERT INTO roles(role_name) VALUES(?)"

	DB.Exec(query, role.RoleName)

	c.JSON(200, gin.H{"message": "role created"})
}

func GetRoles(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM roles")

	var roles []Role

	for rows.Next() {

		var r Role

		rows.Scan(&r.RoleID, &r.RoleName)

		roles = append(roles, r)
	}

	c.JSON(200, roles)
}