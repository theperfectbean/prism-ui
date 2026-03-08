package rag

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/dslipak/pdf"
	"github.com/nguyenthenguyen/docx"
)

func ExtractTextFromUpload(file multipart.File, filename string, contentType string) (string, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	ext := strings.ToLower(filepath.Ext(filename))
	switch {
	case ext == ".txt" || ext == ".md":
		return strings.TrimSpace(string(data)), nil
	case ext == ".html" || strings.Contains(contentType, "text/html"):
		return extractTextFromHTML(data)
	case ext == ".pdf":
		return extractTextFromPDF(data)
	case ext == ".docx":
		return extractTextFromDOCX(data)
	default:
		if strings.HasPrefix(contentType, "text/") {
			return strings.TrimSpace(string(data)), nil
		}
		return "", fmt.Errorf("unsupported document type: %s", filename)
	}
}

func ExtractTextFromURL(urlValue string) (string, error) {
	response, err := http.Get(urlValue)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	return extractTextFromHTML(body)
}

func extractTextFromHTML(content []byte) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(content))
	if err != nil {
		return "", err
	}

	doc.Find("script,style,noscript").Remove()
	text := strings.TrimSpace(doc.Text())
	if text == "" {
		return "", fmt.Errorf("no readable text found")
	}
	return text, nil
}

func extractTextFromPDF(content []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", err
	}

	var builder strings.Builder
	for pageIndex := 1; pageIndex <= reader.NumPage(); pageIndex++ {
		page := reader.Page(pageIndex)
		if page.V.IsNull() {
			continue
		}
		text, textErr := page.GetPlainText(nil)
		if textErr != nil {
			continue
		}
		builder.WriteString(text)
		builder.WriteString("\n")
	}

	text := strings.TrimSpace(builder.String())
	if text == "" {
		return "", fmt.Errorf("no readable text found")
	}
	return text, nil
}

func extractTextFromDOCX(content []byte) (string, error) {
	tmpFile, err := os.CreateTemp("", "prism-*.docx")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.Write(content); err != nil {
		return "", err
	}

	docReader, err := docx.ReadDocxFile(tmpFile.Name())
	if err != nil {
		return "", err
	}
	defer docReader.Close()

	contentText := strings.TrimSpace(docReader.Editable().GetContent())
	if contentText == "" {
		return "", fmt.Errorf("no readable text found")
	}
	return contentText, nil
}
