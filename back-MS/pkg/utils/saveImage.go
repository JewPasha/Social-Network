package utils

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func SaveImage(db *sql.DB, img multipart.File, header *multipart.FileHeader, id, table string) error {
	if err := checkFileType(img); err != nil {
		return errors.New("wrong file type")
	}

	if header.Size > 2<<(10*2) {
		return errors.New("picture file too large, max 2MB")
	}

	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), filepath.Ext(header.Filename))
	filePath := fmt.Sprintf("../front/public/images/%s", fileName)
	if err := createFile(filePath, img); err != nil {
		return err
	}

	query := "UPDATE " + table + " SET image_path=\"" + fileName + "\" WHERE id=\"" + id + "\""

	_, err := db.Exec(query, filePath)

	if err != nil {
		fmt.Println(err.Error())
		return err
	}

	return nil
}

func checkFileType(img multipart.File) error {
	buff := make([]byte, 512)
	_, err := img.Read(buff)
	if err != nil {
		return err
	}

	filetype := http.DetectContentType(buff)
	if filetype != "image/jpeg" && filetype != "image/png" && filetype != "image/jpg" && filetype != "image/gif" {
		err = errors.New("wrong file type. Only jpeg,jpg,png accepted")
		return err
	}

	img.Seek(0, io.SeekStart)

	return nil
}

func createFile(fileName string, img multipart.File) (err error) {
	dst, err := os.Create(fileName)
	if err != nil {
		return
	}
	defer dst.Close()
	_, err = io.Copy(dst, img)

	return
}
