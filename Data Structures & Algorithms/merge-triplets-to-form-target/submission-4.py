class Solution:
    def mergeTriplets(self, triplets: List[List[int]], target: List[int]) -> bool:
        achieved = [False] * 3

        for i in range(len(triplets)):
            if triplets[i][0] > target[0] or triplets[i][1] > target[1] or triplets[i][2] > target[2]:
                continue
            
            for j in range(3):
                if triplets[i][j] == target[j]:
                    achieved[j] = True
            
            if achieved[0] and achieved[1] and achieved[2]:
                return True
        
        return False
