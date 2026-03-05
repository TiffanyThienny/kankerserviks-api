package main

import "github.com/gin-gonic/gin"

type Diagnosis struct {
	DiagnosisID int    `json:"diagnosis_id"`
	ScanID      int    `json:"scan_id"`
	DoctorID    int    `json:"doctor_id"`
	Result      string `json:"diagnosis_result"`
	Notes       string `json:"doctor_notes"`
	ApprovedAt  string `json:"approved_at"`
}

func CreateDiagnosis(c *gin.Context) {

	var d Diagnosis
	c.BindJSON(&d)

	query := "INSERT INTO diagnosis(scan_id,doctor_id,diagnosis_result,doctor_notes,approved_at) VALUES(?,?,?,?,?)"

	DB.Exec(query,
		d.ScanID,
		d.DoctorID,
		d.Result,
		d.Notes,
		d.ApprovedAt,
	)

	c.JSON(200, gin.H{"message": "diagnosis created"})
}

func GetDiagnosis(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM diagnosis")

	var list []Diagnosis

	for rows.Next() {

		var d Diagnosis

		rows.Scan(
			&d.DiagnosisID,
			&d.ScanID,
			&d.DoctorID,
			&d.Result,
			&d.Notes,
			&d.ApprovedAt,
		)

		list = append(list, d)
	}

	c.JSON(200, list)
}