package postgresdao_test

import (
	"database/sql"
	"regexp"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/szehnder/imagehoarder/pkg/models"
	postgresdao "github.com/szehnder/imagehoarder/pkg/postgres-dao"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var _ = Describe("ScanPass", func() {
	const sqlSelectOne = `SELECT * FROM "scan_passes" WHERE "scan_passes"."id" = $1 AND "scan_passes"."deleted_at" IS NULL ORDER BY "scan_passes"."id" LIMIT 1`
	var dao *postgresdao.ScanPassDAO
	var mock sqlmock.Sqlmock
	BeforeEach(func() {
		var db *sql.DB
		var err error
		db, mock, err = sqlmock.New()
		Expect(err).ShouldNot(HaveOccurred())

		gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
		Expect(err).ShouldNot(HaveOccurred())
		mDao := postgresdao.NewScanPassDAO(gdb)
		dao = &mDao
	})
	AfterEach(func() {
		err := mock.ExpectationsWereMet()
		Expect(err).ShouldNot(HaveOccurred())
	})

	Context("Find", func() {
		var now time.Time
		var pass *models.ScanPass
		var rows *sqlmock.Rows
		BeforeEach(func() {
			now = time.Now()
			pass = &models.ScanPass{
				Target:       "target",
				FilesFound:   1,
				ImagesFound:  1,
				StartTime:    now.Unix(),
				FinishedTime: now.Add(time.Hour).Unix(),
				ErrorMsg:     "",
				ImageFiles:   nil,
				ArchivedAt:   0,
			}
			rows = sqlmock.NewRows([]string{"id", "target", "files_found", "images_found", "start_time", "finished_time", "error_msg", "image_files", "archived_at"}).
				AddRow(1, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil)

		})
		It("should find a scan pass", func() {
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectOne)).
				WithArgs(1).
				WillReturnRows(rows)
			first, err := dao.Find(1)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(first.ID).Should(Equal(uint(1)))
			Expect(first.Target).Should(Equal("target"))
			Expect(first.FilesFound).Should(Equal(int64(1)))
			Expect(first.ImagesFound).Should(Equal(int64(1)))
			Expect(first.StartTime).Should(Equal(now.Unix()))
			Expect(first.FinishedTime).Should(Equal(now.Add(time.Hour).Unix()))
			Expect(first.ErrorMsg).Should(Equal(""))
			Expect(first.ArchivedAt).Should(Equal(int64(0)))
		})
		It("should return nil", func() {
			noRows := sqlmock.NewRows([]string{"id", "target", "files_found", "images_found", "start_time", "finished_time", "error_msg", "image_files", "archived_at"})
			const sqlSelectOne = `SELECT * FROM "scan_passes" WHERE "scan_passes"."id" = $1 AND "scan_passes"."deleted_at" IS NULL ORDER BY "scan_passes"."id" LIMIT 1`
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectOne)).
				WithArgs(2).
				WillReturnRows(noRows)
			result, err := dao.Find(2)
			Expect(err).Should(HaveOccurred())
			Expect(result).Should(Equal(models.ScanPass{}))
		})
	})
	Context("FindAll", func() {
		var now time.Time
		var pass *models.ScanPass
		var rows *sqlmock.Rows
		const sqlSelectAllWithArchive = `SELECT * FROM "scan_passes" WHERE "scan_passes"."deleted_at" IS NULL`
		const sqlSelectAll = `SELECT * FROM "scan_passes" WHERE archived_at IS NULL AND "scan_passes"."deleted_at" IS NULL`
		BeforeEach(func() {
			now = time.Now()
			pass = &models.ScanPass{
				Target:       "target",
				FilesFound:   1,
				ImagesFound:  1,
				StartTime:    now.Unix(),
				FinishedTime: now.Add(time.Hour).Unix(),
				ErrorMsg:     "",
				ImageFiles:   nil,
				ArchivedAt:   0,
			}
			rows = sqlmock.NewRows([]string{"id", "target", "files_found", "images_found", "start_time", "finished_time", "error_msg", "image_files", "archived_at", "deleted_at"}).
				AddRow(1, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil, nil)
		})
		It("should find all the scan passes", func() {
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectAll)).
				WillReturnRows(rows)
			list, err := dao.FindAll(false)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(len(list)).Should(Equal(1))
		})
		It("should include the archive", func() {
			rows.AddRow(2, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, now, nil)
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectAllWithArchive)).
				WillReturnRows(rows)
			list, err := dao.FindAll(true)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(len(list)).Should(Equal(2))
		})
		It("should exclude soft deleted passes", func() {
			rows.AddRow(3, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil, now)
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectAllWithArchive)).
				WillReturnRows(rows)
			list, err := dao.FindAll(true)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(len(list)).Should(Equal(2))
		})

	})
	Context("archive", func() {
		var now time.Time
		var pass *models.ScanPass
		var rows *sqlmock.Rows
		//const sqlSelectAllWithArchive = `SELECT * FROM "scan_passes" WHERE "scan_passes"."deleted_at" IS NULL`
		//const sqlSelectAll = `SELECT * FROM "scan_passes" WHERE archived_at IS NULL AND "scan_passes"."deleted_at" IS NULL`
		BeforeEach(func() {
			now = time.Now()
			pass = &models.ScanPass{
				Target:       "target",
				FilesFound:   1,
				ImagesFound:  1,
				StartTime:    now.Unix(),
				FinishedTime: now.Add(time.Hour).Unix(),
				ErrorMsg:     "",
				ImageFiles:   nil,
				ArchivedAt:   0,
			}
			rows = sqlmock.NewRows([]string{"id", "target", "files_found", "images_found", "start_time", "finished_time", "error_msg", "image_files", "archived_at", "deleted_at"}).
				AddRow(1, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil, nil)
		})
		AfterEach(func() {
			err := mock.ExpectationsWereMet()
			Expect(err).ShouldNot(HaveOccurred())
		})
		It("should archive", func() {
			const sqlArchive = `UPDATE scan_passes SET archived_at = NOW() WHERE id = $1`
			rows.AddRow(3, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, nil, now)
			rows.AddRow(4, pass.Target, pass.FilesFound, pass.ImagesFound, pass.StartTime, pass.FinishedTime, pass.ErrorMsg, nil, now, now)

			mock.ExpectExec(regexp.QuoteMeta(sqlArchive)).
				WithArgs(3).
				WillReturnResult(sqlmock.NewResult(1, 1))
			mock.ExpectQuery(regexp.QuoteMeta(sqlSelectOne)).
				WithArgs(4).
				WillReturnRows(rows)
			err := dao.Archive(3)
			Expect(err).ShouldNot(HaveOccurred())
			//item, err := dao.Find(4)
			//Expect(err).ShouldNot(HaveOccurred())
			//Expect(item.ArchivedAt).ShouldNot(BeNil())
		})
	})
})
