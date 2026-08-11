package utils

import (
	"drone-forum/config"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// UploadFile 上传文件
func UploadFile(file *multipart.FileHeader, subDir string, allowExts string) (string, error) {
	// 获取文件扩展名
	ext := filepath.Ext(file.Filename)
	ext = strings.ToLower(ext)

	// 验证文件扩展名
	if !strings.Contains(allowExts, ext) {
		return "", fmt.Errorf("不支持的文件格式: %s", ext)
	}

	// 验证文件大小 (MB) - 从配置读取
	maxSizeMB := config.GlobalConfig.Upload.MaxSize
	if maxSizeMB <= 0 {
		maxSizeMB = 50
	}
	if file.Size > int64(maxSizeMB)*1024*1024 {
		return "", fmt.Errorf("文件大小超过限制(最大%dMB)", maxSizeMB)
	}

	// 创建上传目录
	uploadPath := filepath.Join("./static", subDir)
	if err := os.MkdirAll(uploadPath, os.ModePerm); err != nil {
		return "", fmt.Errorf("创建上传目录失败: %w", err)
	}

	// 生成唯一文件名
	fileName := fmt.Sprintf("%s_%s%s", time.Now().Format("20060102150405"), uuid.New().String()[:8], ext)
	filePath := filepath.Join(uploadPath, fileName)

	// 打开源文件
	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("打开上传文件失败: %w", err)
	}
	defer src.Close()

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()

	// 复制文件内容
	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("保存文件失败: %w", err)
	}

	// 返回可访问的URL路径
	url := fmt.Sprintf("/static/%s/%s", subDir, fileName)
	return url, nil
}

// GetImageAllowExts 获取允许的图片扩展名
func GetImageAllowExts() string {
	return ".jpg,.jpeg,.png,.gif,.bmp,.webp"
}

// GetVideoAllowExts 获取允许的视频扩展名
func GetVideoAllowExts() string {
	return ".mp4,.avi,.mov,.mkv"
}

// IsImageFile 判断是否为图片文件
func IsImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return strings.Contains(GetImageAllowExts(), ext)
}

// IsVideoFile 判断是否为视频文件
func IsVideoFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return strings.Contains(GetVideoAllowExts(), ext)
}
