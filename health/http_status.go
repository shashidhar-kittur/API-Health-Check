package health
import(
	"net/http"
	"time"
)

func Httpstatus(url string) (status string, info string, severity string, err error){

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	res,err := client.Head(url)
	if err != nil{
        return "", 0, "", err
	}

	defer res.Body.Close()

	 status  = res.Status
	 code  := res.StatusCode
	 severity  = "" 
	switch{
	case code >= 200 && code < 300:
		severity = "Good"
		info = "OK"
	case code >= 300 && code < 400:
		severity = "Moderate"
		info = "Redirect"
	case code >= 400 && code < 500:
		severity = "Bad"
		info = "Client Error"
	case code >= 500:
		severity = "Bad"
		info = "Server Error"

	default:
		info = "Unknown" 

	}
	return
}