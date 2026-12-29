"""Cooperative request budget shared by the HTTP service and owner transports."""
from contextvars import ContextVar
import threading
import time

current = ContextVar("doobtube_request_budget", default=None)

class RequestCancelled(RuntimeError):
    pass

class Budget:
    def __init__(self, seconds, disconnected=lambda: False):
        self.end = time.monotonic() + seconds
        self.disconnected = disconnected
        self.cancelled = threading.Event()

    def remaining(self):
        if self.cancelled.is_set() or self.disconnected():
            self.cancelled.set()
            raise RequestCancelled("request cancelled")
        remaining = self.end - time.monotonic()
        if remaining <= 0:
            self.cancelled.set()
            raise RequestCancelled("request deadline")
        return remaining

def remaining(maximum):
    budget = current.get()
    return min(maximum, budget.remaining()) if budget else maximum

def checkpoint():
    budget = current.get()
    if budget:
        budget.remaining()
