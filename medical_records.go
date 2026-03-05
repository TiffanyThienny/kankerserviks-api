package main

import "github.com/gin-gonic/gin"

type MedicalRecord struct {
	RecordID   int    `json:"record_id"`
	UserID     int    `json:"user_id"`
	Department string `json:"department"`
}

func CreateMedicalRecord(c *gin.Context) {

	var mr MedicalRecord
	c.BindJSON(&mr)

	query := "INSERT INTO medical_records(user_id,department) VALUES(?,?)"

	DB.Exec(query,
		mr.UserID,
		mr.Department,
	)

	c.JSON(200, gin.H{"message": "medical record created"})
}

func GetMedicalRecords(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM medical_records")

	var records []MedicalRecord

	for rows.Next() {

		var r MedicalRecord

		rows.Scan(
			&r.RecordID,
			&r.UserID,
			&r.Department,
		)

		records = append(records, r)
	}

	c.JSON(200, records)
}