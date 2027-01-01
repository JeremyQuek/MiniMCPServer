import sys
from sympy import sympify, N, Expr

r = sympify(sys.argv[1])

print("exact:", r)

if isinstance(r, Expr):
    print("decimal:", N(r))