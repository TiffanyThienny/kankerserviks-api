package main

import "github.com/gin-gonic/gin"

type Doctor struct {
	DoctorID      int    `json:"doctor_id"`
	UserID        int    `json:"user_id"`
	Specialization string `json:"specialization"`
	LicenseNumber string `json:"license_number"`
}

func CreateDoctor(c *gin.Context) {

	var doctor Doctor
	c.BindJSON(&doctor)

	query := "INSERT INTO doctors(user_id,specialization,license_number) VALUES(?,?,?)"

	DB.Exec(query,
		doctor.UserID,
		doctor.Specialization,
		doctor.LicenseNumber,
	)

	c.JSON(200, gin.H{"message": "doctor created"})
}

func GetDoctors(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM doctors")

	var doctors []Doctor

	for rows.Next() {

		var d Doctor

		rows.Scan(
			&d.DoctorID,
			&d.UserID,
			&d.Specialization,
			&d.LicenseNumber,
		)

		doctors = append(doctors, d)
	}

	c.JSON(200, doctors)
}