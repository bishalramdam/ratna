numbers = (1..200000).to_a
squares = numbers.map { |n| n * n }
evens = squares.select { |n| n % 2 == 0 }
puts evens.sum
