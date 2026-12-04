func lemonadeChange(bills []int) bool {
	cash := make(map[int]int)

	for _, b := range bills{
		cash[b]++
		switch b{				
			case 10:
				 n, ok := cash[5]
				 if ok && n > 0{
					cash[5]--
				 }else{
					return false
				 }
			case 20:
			   if n, ok := cash[5]; ok && n >= 3{
					cash[5] -=3 
			   }else {
				 n1, ok1 := cash[10]
				 n2, ok2 := cash[5]

				 if ok1 && ok2 && n1 > 0 && n2 > 0{
					cash[10]--
					cash[5]--
				 }else{
					return false
				 }
					
				}

			   }
		}	

return true
}

