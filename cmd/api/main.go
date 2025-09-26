package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/core"
)

func main() {
	injector, err := config.SetupDependencies(false)
	if err != nil {
		log.Fatalf("Failed to setup dependencies: %v", err)
	}

	// Initialize core services
	scanPassService := do.MustInvoke[*core.ScanPassService](injector)
	potentialMatchService := do.MustInvoke[*core.PotentialMatchService](injector)

	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.GET("/scan-passes", getScanPasses(scanPassService))
		api.GET("/scan-passes/:id", getScanPassDetails(scanPassService))
		api.GET("/scan-passes/:id/matches", getPotentialMatches(potentialMatchService))
		api.POST("/matches/:id/ignore", ignorePotentialMatch(potentialMatchService))
		api.POST("/matches/:id/archive", archivePotentialMatch(potentialMatchService))
		api.DELETE("/scan-passes/:id", deleteScanPass(scanPassService))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func getScanPasses(service *core.ScanPassService) gin.HandlerFunc {
	return func(c *gin.Context) {
		scanPasses, err := service.GetScanPasses(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, scanPasses)
	}
}

func getScanPassDetails(service *core.ScanPassService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		scanID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scan ID"})
			return
		}

		scanPass, err := service.GetScanPassDetails(c.Request.Context(), scanID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Scan pass not found"})
			return
		}
		log.Printf("Scan pass start time: %v", scanPass.StartTime)
		c.JSON(http.StatusOK, scanPass)
	}
}

func getPotentialMatches(service *core.PotentialMatchService) gin.HandlerFunc {
	return func(c *gin.Context) {
		scanPassID := c.Param("id")
		id, err := strconv.ParseInt(scanPassID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scan ID"})
			return
		}

		matches, err := service.GetPotentialMatches(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, matches)
	}
}

func ignorePotentialMatch(service *core.PotentialMatchService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		matchID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
			return
		}

		if err := service.IgnorePotentialMatch(c.Request.Context(), matchID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	}
}

func archivePotentialMatch(service *core.PotentialMatchService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		matchID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
			return
		}

		if err := service.ArchivePotentialMatch(c.Request.Context(), matchID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	}
}

func deleteScanPass(service *core.ScanPassService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		scanID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scan ID"})
			return
		}

		if err := service.DeleteScanPass(c.Request.Context(), scanID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	}
}
