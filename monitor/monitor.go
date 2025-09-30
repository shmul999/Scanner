package monitor

import (
	"os"
	"path/filepath"
)

type FolderSize struct {
	Name string
	Size uint64
}

func GetFolderSizes(path string) ([]FolderSize, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var result []FolderSize
	for _, entry := range entries {
		if entry.IsDir() {
			fullPath := filepath.Join(path, entry.Name())
			var total uint64

			err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					// Пропускаем файлы/папки с ошибками доступа
					return nil
				}
				if !info.IsDir() {
					total += uint64(info.Size())
				}
				return nil
			})

			if err == nil {
				result = append(result, FolderSize{
					Name: entry.Name(),
					Size: total,
				})
			}
		}
	}
	return result, nil
}
