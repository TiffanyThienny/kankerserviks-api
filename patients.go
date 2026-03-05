package main

import "github.com/gin-gonic/gin"

type Patient struct {
	PatientID int    `json:"patient_id"`
	UserID    int    `json:"user_id"`
	History   string `json:"medical_history"`
}

func CreatePatient(c *gin.Context) {

	var patient Patient
	c.BindJSON(&patient)

	query := "INSERT INTO patients(user_id,medical_history) VALUES(?,?)"

	DB.Exec(query,
		patient.UserID,
		patient.History,
	)

	c.JSON(200, gin.H{"message": "patient created"})
}

func GetPatients(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM patients")

	var patients []Patient

	for rows.Next() {

		var p Patient

		rows.Scan(
			&p.PatientID,
			&p.UserID,
			&p.History,
		)

		patients = append(patients, p)
	}

	c.JSON(200, patients)
}