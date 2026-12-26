import socket
from decode_test import decode_response


def encode_name(domain):
    return b''.join(
        bytes([len(part)]) + part.encode()
        for part in domain.split('.')
    ) + b'\x00'


def build_query():
    header = b'\xaa\xbb\x01\x00\x00\x03\x00\x00\x00\x00\x00\x00'

    # google.com -> A (expected: answer found)
    question1 = encode_name("google.com") + b'\x00\x01\x00\x01'

    # google.com -> AAAA (expected: NODATA, assuming no AAAA record)
    question2 = encode_name("google.com") + b'\x00\x1c\x00\x01'

    # unknown domain -> A (expected: NXDOMAIN)
    question3 = encode_name("unknown.com") + b'\x00\x01\x00\x01'

    return header + question1 + question2 + question3


def query_dns(server_ip="127.0.0.1"):
    query_packet = build_query()

    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    sock.settimeout(3.0)

    try:
        sock.sendto(query_packet, (server_ip, 8080))
        response, _ = sock.recvfrom(512)

        decode_response(response)

        print(f"\nReceived {len(response)} bytes from {server_ip}")

    except socket.timeout:
        print("DNS request timed out.")

    finally:
        sock.close()


if __name__ == "__main__":
    query_dns()