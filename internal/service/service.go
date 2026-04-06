package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertData(content string) (string, error) {
	if content == "" {
		return "", errors.New("файл пустой")
	}

	isMorse := strings.IndexFunc(content, func(r rune) bool {
		return r != '.' && r != '-' && r != ' ' && r != '/'
	}) == -1
	if isMorse {
		return morse.ToText(content), nil
	}
	return morse.ToMorse(content), nil
}
