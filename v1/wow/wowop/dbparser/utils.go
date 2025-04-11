package dbparser

import "strings"

// splitTables splits the content of a huge lua table into multiple tables
func splitTables(content string) []string {
	result := make([]string, 0)
	lines := strings.Split(content, "\n")
	length := len(lines)
	prefix := "WOWOP_DATABASE_CN={"
	suffix := "},}"

	for i := 0; i < length; i++ {
		line := lines[i]
		if strings.HasPrefix(line, "WOWOP_DATABASE_CN") {
			// remove the last \n
			fixed := line[:len(line)-1]
			fixed += suffix
			result = append(result, fixed)
		} else if strings.Contains(line, "\"]={[\"") {
			fixed := prefix + line
			for i++; i < length; i++ {
				if !strings.HasPrefix(lines[i], "},") {
					fixed += lines[i]
				} else {
					break
				}
			}
			fixed += suffix
			result = append(result, fixed)
		}
	}
	return result
}
