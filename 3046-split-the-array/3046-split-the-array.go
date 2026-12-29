func isPossibleToSplit(nums []int) bool {

    hash := make(map[int]int)

    for _,val := range nums {
          hash[val]++
    }

    for _,co := range hash {
          if co > 2 {
              return false
          }
    }
    
    return true
}