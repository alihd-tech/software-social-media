package software

import "testing"

func TestDetailsValidation(t *testing.T){
 for _,u:=range []string{"http://example.com","javascript:alert(1)","https://user:pass@example.com","https://","https://example.com/abc def","https://example.com\\foo"}{if httpsURL(u){t.Errorf("accepted unsafe URL %q",u)}}
 if !httpsURL("https://example.org/docs")||!httpsURL(""){t.Fatal("rejected valid URL")}
 d:=Details{Tagline:"  A product ",Category:" Tools ",Published:true,Technologies:[]string{"Go","go"," React "}}
 if !d.normalize()||d.Tagline!="A product"||len(d.Technologies)!=2||d.Screenshots==nil{t.Fatal("normalization failed")}
 if (&Details{Published:true}).normalize(){t.Fatal("accepted incomplete publication")}
 if (&Details{Screenshots:make([]string,7)}).normalize(){t.Fatal("accepted too many screenshots")}
 if (&Details{Description:"bad\x00"}).normalize(){t.Fatal("accepted NUL")}
}
