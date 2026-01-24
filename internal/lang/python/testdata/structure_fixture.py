class Foo:
    def __init__(self, x: int):
        self.x = x

    @property
    def value(self) -> int:
        return self.x

def top(a, b) -> int:
    return 1

def outer():
    def inner(y):
        return y
    return inner(1)

class Baz:
    pass

class Qux:
    pass

class Bar(Baz,
          Qux):
    pass

async def coro(a,
               b):
    return a + b

# stub
def stub(x: int) -> int: ...
