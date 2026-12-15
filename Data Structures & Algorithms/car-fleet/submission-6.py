class Solution:
    def carFleet(self, target: int, position: List[int], speed: List[int]) -> int:
        def delta(p,a, b):
            return (p - a) / b

        stack = []
        p2 = []
        for i in range(len(position)):
            p2.append([position[i], delta(target, position[i], speed[i])])

        p2.sort()
        for car, change in p2:
            while stack and stack[-1] <= change:
                stack.pop()
            stack.append(change)
        

        return len(stack)
         