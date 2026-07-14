package health
import (
"text/tabwriter"
"fmt"
"os"
)
type Result struct {
	Group string 
	Check string 
	Status string
	Severity string
	Details string
}
var header = []string{"GROUP", "CHECK", "SEVERITY", "DETAILS", "STATUS"}

func printtable(results...Result) {
	w:= tabwriter.NewWriter(os.Stdout,0,0,4,' ',0)
	defer w.Flush()
	for _, item := range header{
		fmt.Fprint(w, item,"\t")
	}
	fmt.Fprintln(w)
	for _, result := range results{
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
		result.Group,
		result.Check,
		result.Severity,
		result.Details,
		result.Status,
	)		
		
	}

}

func (r Result) singleres(){
		printtable(r)
}
func allchecks(r... Result){
	printtable(r...)
}


