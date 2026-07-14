package health

import (
	"net/http"
	"time"
)

func Httpstatus(url string) error {

	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	res, err := client.Head(url)
	if err != nil {
        return err
    }
	defer res.Body.Close()


	var code int = res.StatusCode
	severity := ""
	info := ""
	status := ""
	switch {
	case code >= 200 && code < 300:
		severity = "Good"
		info = "OK - Running Normally"
		status = "PASS"
	case code >= 300 && code < 400:
		severity = "Moderate"
		info = "Redirect"
		status = "WARN"
	case code >= 400 && code < 500:
		severity = "Bad"
		info = "Client Error"
		status = "FAIL"
	case code >= 500:
		severity = "Bad"
		info = "Server Error"
		status = "FAIL"

	default:
		severity = "Unknown"
		info = "Unknown"
		status = "UNKNOWN"
	}

	httpres := Result{
		Group:    "liveness",
		Check:    "http_status",
		Severity: severity,
		Details:  info,
		Status:   status,
	}

	httpres.singleres()
	return nil
}
