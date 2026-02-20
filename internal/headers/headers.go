package headers

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Headers map[string]string

func ParseHeaders(lines []string) (Headers, error) {
	res := make(map[string]string)
	for _, line := range lines {
		name, value, err := parseHeader(line)
		if err != nil {
			return res, fmt.Errorf("cannot parse header '%s': %w", line, err)
		}

		// 1. field name is case insensitive
		// so we just make all lowercase for simplicity
		lowerCasedName := strings.ToLower(name)

		// 2. if there are repetitive field names - their values are joined with ' ,'
		if _, hasValue := res[lowerCasedName]; hasValue {
			res[lowerCasedName] = fmt.Sprintf("%s,%s", res[lowerCasedName], value)
		} else {
			res[lowerCasedName] = value
		}
	}

	return res, nil
}

func parseHeader(line string) (key, value string, err error) {
	pattern := regexp.MustCompile(`^([\w` + `!#$%&'*+.^` + "`" + `_|~-]+):(.*)$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil || len(matches) != 3 {
		return "", "", errors.New("header line is malformed")
	}
	return matches[1], strings.TrimSpace(matches[2]), nil
}
