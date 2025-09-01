package untils

import "strings"

// форматирование строк, чтобы не писать повторяющийся код, возможно в отдельный пакет вынесу
func Formatting(a string) string {
	a = strings.ToLower(a)
	a = strings.ReplaceAll(a, " ", "") // strings.TrimSpace удаляет только в начаел и конце

	return a

}
