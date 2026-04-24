## Basic:
class Solution:
    def furthestDistanceFromOrigin(self, moves: str) -> int:
        left = 0
        right = 0
        blank = 0
        for i in moves:
            if i == "R":
                right += 1
            elif i == "L":
                left += 1
            else:
                blank += 1
        return abs(left - right) + blank


## Improved:
class Solution:
    def furthestDistanceFromOrigin(self, moves: str) -> int:
        left = moves.count("L")
        right = moves.count("R")
        blank = moves.count("_")
        return abs(left - right) + blank
