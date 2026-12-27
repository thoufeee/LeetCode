func trafficSignal(timer int) string {

    if timer == 0 {
         return "Green"
    }else if timer == 30 {
          return "Orange"
    }else if  timer > 30 {
        if timer <= 90 {
           return "Red"
        }
    }
         return "Invalid"
    
    
}