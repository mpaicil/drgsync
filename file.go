package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

func AgeData(filePath string) (time.Duration, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		sendNotification("Error en la lectura del archivo: " + err.Error())
		return -1, err
	}

	age := time.Since(info.ModTime())
	sendNotification(fmt.Sprintf("El archivo %s tiene una antigüedad de: %s", filePath, age.String()))

	return age, nil
}

func CopyFile(srcPath, destPath string) (int64, error) {
	source, err := os.Open(srcPath)
	if err != nil {
		return 0, fmt.Errorf("no se pudo abrir el archivo de origen: %w", err)
	}
	defer source.Close()

	destination, err := os.Create(destPath)
	if err != nil {
		return 0, fmt.Errorf("no se pudo crear el archivo de destino: %w", err)
	}
	defer destination.Close()

	bytesCopied, err := io.Copy(destination, source)
	if err != nil {
		return 0, fmt.Errorf("error al copiar el contenido del archivo: %w", err)
	}

	err = destination.Sync()
	if err != nil {
		sendNotification(fmt.Sprintf("Advertencia: No se pudo sincronizar el archivo de destino: %v", err))
	}

	return bytesCopied, nil
}
