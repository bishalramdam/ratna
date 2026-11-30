numbers = list(range(1, 200001))
squares = list(map(lambda n: n * n, numbers))
evens = list(filter(lambda n: n % 2 == 0, squares))
print(sum(evens))
