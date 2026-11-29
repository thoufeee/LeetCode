func canAliceWin(n int) bool {
    
  value := 10
  res := true
  
  for n >= value {
       n -=value
       value--

       res = !res

  }

    return !res;
}