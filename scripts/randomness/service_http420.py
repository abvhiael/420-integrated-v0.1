"""Private TLS service listener with bounded concurrent handshakes."""

import shutil
import socketserver
import ssl
import threading
from http.server import HTTPServer


class PrivateTLSServer(socketserver.ThreadingMixIn, HTTPServer):
    daemon_threads = True
    request_queue_size = 16

    def __init__(self, address, handler, context, max_connections=16):
        if context.verify_mode != ssl.CERT_REQUIRED or context.minimum_version < ssl.TLSVersion.TLSv1_3:
            raise ValueError("private services require TLS 1.3 client authentication")
        self.context = context
        self.slots = threading.BoundedSemaphore(max_connections)
        super().__init__(address, handler)

    def process_request(self, request, client_address):
        if not self.slots.acquire(blocking=False):
            self.shutdown_request(request)
            return
        try:
            super().process_request(request, client_address)
        except BaseException:
            self.slots.release()
            raise

    def process_request_thread(self, request, client_address):
        try:
            # The listening socket remains a plain TCP socket. Render's TCP
            # readiness probe can open and close it without blocking accept().
            request.settimeout(5)
            with self.context.wrap_socket(request, server_side=True) as connection:
                super().process_request_thread(connection, client_address)
        except OSError:
            # A failed or incomplete TLS handshake must never log peer data.
            pass
        finally:
            request.close()
            self.slots.release()

    def handle_error(self, request, client_address):
        # Handler errors must not emit request or credential material.
        pass


def disk_ready(path):
    usage = shutil.disk_usage(path)
    # Leave headroom for the database and its write-ahead log.
    return usage.free * 10 >= usage.total
