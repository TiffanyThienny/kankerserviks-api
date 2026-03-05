package main

import "github.com/gin-gonic/gin"

type CTScan struct {
	ScanID    int    `json:"scan_id"`
	PatientID int    `json:"patient_id"`
	RecordID  int    `json:"record_id"`
	Image     string `json:"scan_image"`
	AIResult  string `json:"ai_result"`
	ScanDate  string `json:"scan_date"`
	Status    string `json:"status"`
}

func CreateCTScan(c *gin.Context) {

	var scan CTScan
	c.BindJSON(&scan)

	query := "INSERT INTO ct_scans(patient_id,record_id,scan_image,ai_result,scan_date,status) VALUES(?,?,?,?,?,?)"

	DB.Exec(query,
		scan.PatientID,
		scan.RecordID,
		scan.Image,
		scan.AIResult,
		scan.ScanDate,
		scan.Status,
	)

	c.JSON(200, gin.H{"message": "ct scan created"})
}

func GetCTScans(c *gin.Context) {

	rows, _ := DB.Query("SELECT * FROM ct_scans")

	var scans []CTScan

	for rows.Next() {

		var s CTScan

		rows.Scan(
			&s.ScanID,
			&s.PatientID,
			&s.RecordID,
			&s.Image,
			&s.AIResult,
			&s.ScanDate,
			&s.Status,
		)

		scans = append(scans, s)
	}

	c.JSON(200, scans)
}