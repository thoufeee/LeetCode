func isPrefixString(s string, words []string) bool {

    res := false

    s2 := ""

    for _,val:= range words {
            s2 += val

            if s2 ==  s {
                 return true
            }
    }
    
    return res
}