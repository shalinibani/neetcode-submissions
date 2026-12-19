class Solution:
    def isAnagram(self, s: str, t: str) -> bool:
        countS, countT = {}, {}

        for l in s:
            countS[l] = countS.get(l, 0)+1

        for l in t:
            countT[l] = countT.get(l, 0)+1

        if len(countS) != len(countT):
            return False

        for l, v in countS.items():
            if l not in countT:
                return False
            if countT[l] != v:
                return False

        return True


