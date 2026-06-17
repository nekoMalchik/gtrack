package helpers

import (
	"fmt"
	"strings"
	"time"
)

func FormatTimeFromUnix(timestamp int) string {
	return fmt.Sprintf("%02d:%02d:%02d",
		(timestamp-(timestamp%3600))/3600,
		(timestamp-(timestamp%60)-(timestamp-(timestamp%3600)))/60,
		timestamp%60,
	)
}

func GetFormattedDomain(domain string) string {
	if strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://") {
		return domain
	} else {
		return "https://" + domain
	}
}

func JiraStringToDuration(durStr string) (int, error) {
	d, err := time.ParseDuration(durStr)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q, use format like 2h30m or 45m (d - days - is not supported)", durStr)
	}
	return int(d.Seconds()), nil
}
