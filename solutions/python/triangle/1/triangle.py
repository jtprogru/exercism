def triangle_checker(sides: list) -> bool:
    a, b, c = sorted(sides)
    return a > 0 and a + b >= c


def equilateral(sides: list) -> bool:
    if not triangle_checker(sides):
        return False
    a, b, c = sides
    return a == b == c


def isosceles(sides: list):
    if not triangle_checker(sides):
        return False
    a, b, c = sides

    return a in (b, c) or b == c


def scalene(sides: list) -> bool:
    if not triangle_checker(sides):
        return False
    a, b, c = sides
    return a not in (b, c) and b != c
