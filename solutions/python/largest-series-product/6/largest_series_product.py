"""Операции над последовательностями цифр."""


def largest_product(series, size):
    """Вернуть наибольшее произведение size соседних цифр строки series."""
    if size < 0:
        raise ValueError("span must not be negative")
    if size > len(series):
        raise ValueError("span must not exceed string length")
    if not all(char.isdigit() for char in series):
        raise ValueError("digits input must only contain digits")
    if size == 0:
        return 1

    digits = [int(char) for char in series]
    max_product = 0
    for idx in range(len(digits) - size + 1):
        product = 1
        for digit_idx in range(idx, idx + size):
            product *= digits[digit_idx]
        max_product = max(max_product, product)
    return max_product
