func toggleLightBulbs(bulbs []int) []int {

    res := [] int {}

    hash := make(map[int]int)

    for _,val := range bulbs {
           hash[val]++
    }
    

    for val,co := range hash {
        if co % 2 == 1 {
              res = append(res, val)
        }
    }

	sort.Slice(res, func(i, j int) bool {
		return res[i] < res[j]
	})

      return res
   
}