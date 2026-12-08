package utils

import "gorm.io/gorm"

func ConvertDeletedAtToString(deletedAt gorm.DeletedAt) string {
	if !deletedAt.Valid {
		return "" // 未删除返回空字符串
	}
	return deletedAt.Time.Format("2006-01-02 15:04:05")
}
