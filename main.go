package main

import "github.com/gin-gonic/gin"

func main() {

	ConnectDatabase()

	r := gin.Default()

	r.POST("/users", CreateUser)
	r.GET("/users", GetUsers)

	r.POST("/doctors", CreateDoctor)
	r.GET("/doctors", GetDoctors)

	r.POST("/patients", CreatePatient)
	r.GET("/patients", GetPatients)

	r.POST("/medicalrecords", CreateMedicalRecord)
	r.GET("/medicalrecords", GetMedicalRecords)

	r.POST("/ctscans", CreateCTScan)
	r.GET("/ctscans", GetCTScans)

	r.POST("/diagnosis", CreateDiagnosis)
	r.GET("/diagnosis", GetDiagnosis)

	r.Run(":8080")
}
