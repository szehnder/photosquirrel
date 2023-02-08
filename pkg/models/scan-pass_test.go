package models_test

import (
	"database/sql"
	"fmt"
	"github.com/DATA-DOG/go-sqlmock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"regexp"
	"time"
)

var _ = Describe("ScanPass", func() {
	var dao *models.ScanPassDAO
	var mock sqlmock.Sqlmock
	BeforeEach(func() {
		var db *sql.DB
		var err error
		db, mock, err = sqlmock.New()
		Expect(err).ShouldNot(HaveOccurred())

		gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
		Expect(err).ShouldNot(HaveOccurred())
		mDao := models.NewScanPassDAO(gdb)
		dao = &mDao
	})
	AfterEach(func() {
		err := mock.ExpectationsWereMet()
		Expect(err).ShouldNot(HaveOccurred())
	})

	Context("Find", func() {
		It("should find a scan pass", func() {
			now := time.Now()
			pass := &models.ScanPass{
				Target:       "target",
				FilesFound:   1,
				ImagesFound:  1,
				StartTime:    now,
				FinishedTime: now.Add(time.Hour),
				ErrorMsg:     "",
				ImageFiles:   nil,
				ArchivedAt:   nil,
			}
			rows := sqlmock.NewRows([]string{"id", "target", "files_found", "images_found", "start_time", "finished_time", "error_msg", "image_files", "archived_at"}).
				AddRow(1, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil)
			const sqlSelectOne = `SELECT * FROM "scan_passes" WHERE id = $1 AND "scan_passes"."deleted_at" IS NULL ORDER BY "scan_passes"."id" LIMIT 1`
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectOne)).
				WithArgs(1).
				WillReturnRows(rows)

			first, err := dao.Find(1)
			fmt.Println(first)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(first.ID).Should(Equal(uint(1)))
			Expect(first.Target).Should(Equal("target"))
			Expect(first.FilesFound).Should(Equal(int64(1)))
			Expect(first.ImagesFound).Should(Equal(int64(1)))
			Expect(first.StartTime).Should(Equal(now))
			Expect(first.FinishedTime).Should(Equal(now.Add(time.Hour)))
			Expect(first.ErrorMsg).Should(Equal(""))
			Expect(first.ArchivedAt).Should(BeNil())
		})
	})
})
