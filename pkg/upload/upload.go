package upload

import (
	"crypto/md5"
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 允许的图片类型
var AllowedImageTypes = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
}

// SaveImage 保存图片文件
func SaveImage(file *multipart.FileHeader, directory string) (string, error) {
	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !AllowedImageTypes[ext] {
		return "", errors.New("不支持的图片格式，只允许 jpg、jpeg、png、gif 格式")
	}

	// 检查文件大小（限制为 2MB）
	if file.Size > 2*1024*1024 {
		return "", errors.New("图片大小不能超过 2MB")
	}

	// 确保目录存在
	uploadDir := filepath.Join("assets", "uploads")
	err := os.MkdirAll(uploadDir, 0755)
	if err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 生成唯一的文件名
	now := time.Now()
	h := md5.New()
	h.Write([]byte(fmt.Sprintf("%s%d", file.Filename, now.UnixNano())))
	filename := fmt.Sprintf("%x%s", h.Sum(nil), ext)
	filepath := filepath.Join(uploadDir, filename)

	// 保存文件
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	// 读取文件内容并写入
	buffer := make([]byte, 1024)
	for {
		n, err := src.Read(buffer)
		if err != nil {
			break
		}
		dst.Write(buffer[:n])
	}

	// 返回相对路径（使用正斜杠作为分隔符）
	relativePath := fmt.Sprintf("/uploads/%s", filename)
	return relativePath, nil
}

// 允许的文档类型
var AllowedDocumentTypes = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".txt":  true,
}

// SaveDocument 保存文档文件
func SaveDocument(file *multipart.FileHeader, directory string) (string, error) {
	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !AllowedDocumentTypes[ext] {
		return "", errors.New("不支持的文档格式，只允许 PDF、DOC、DOCX、TXT 格式")
	}

	// 检查文件大小（限制为 10MB）
	if file.Size > 10*1024*1024 {
		return "", errors.New("文档大小不能超过 10MB")
	}

	// 确保目录存在
	uploadDir := filepath.Join("assets", "uploads", "documents")
	err := os.MkdirAll(uploadDir, 0755)
	if err != nil {
		return "", fmt.Errorf("创建目录失败: %v", err)
	}

	// 生成唯一的文件名
	now := time.Now()
	h := md5.New()
	h.Write([]byte(fmt.Sprintf("%s%d", file.Filename, now.UnixNano())))
	filename := fmt.Sprintf("%x%s", h.Sum(nil), ext)
	filepath := filepath.Join(uploadDir, filename)

	// 保存文件
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %v", err)
	}
	defer src.Close()

	dst, err := os.Create(filepath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	// 读取文件内容并写入
	buffer := make([]byte, 1024)
	for {
		n, err := src.Read(buffer)
		if err != nil {
			break
		}
		dst.Write(buffer[:n])
	}

	// 返回相对路径（使用正斜杠作为分隔符）
	relativePath := fmt.Sprintf("/uploads/documents/%s", filename)
	return relativePath, nil
}
