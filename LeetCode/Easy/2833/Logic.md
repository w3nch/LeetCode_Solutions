### Key Observations
1.Distance depends only on net movement.
- The furthest distance from the origin is determined by the absolute difference between left and right moves.
- Example: LLR results in net movement 2 - 1 = 1 to the left, distance = 1.

2.Underscores (_) are flexible.
- To maximize distance, every '_' should be replaced with the move that extends the net difference in the current dominant direction.
- Essentially, they all contribute positively to the distance.

3.Formula for maximum distance:
- Let left = count of 'L'
- Let right = count of 'R'
- Let blank = count of '_'
- Maximum distance = abs(left - right) + blank
### Reasoning Behind the Approach
- By counting 'L', 'R', and '_' separately, we capture the essential contributions of each move.
- The absolute difference abs(left - right) gives the net effect of moves that are already fixed.
- Adding blank simulates the optimal assignment of underscores to the dominant direction.
- This approach avoids unnecessary simulation or iteration over all possible sequences of moves.
- Time Complexity: O(n), where n is the length of moves.
- Space Complexity: O(1), only counters are used.
