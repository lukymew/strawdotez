"""Abre o menu num terminal de mentira, do tamanho de um celular, passa por todas as
abas, cria um backup e sai. Usado pelo scripts/simular.sh."""
import fcntl
import os
import pty
import select
import struct
import sys
import termios
import time

binary, home = sys.argv[1], sys.argv[2]
RIGHT, DOWN, ENTER = b"\x1b[C", b"\x1b[B", b"\r"
TABS = 10
BACKUP = 8  # posição da aba Backup

pid, fd = pty.fork()
if pid == 0:
    os.execv(binary, [binary])

fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 46, 0, 0))
screen = b""


def read(seconds):
    global screen
    end = time.time() + seconds
    while time.time() < end:
        if select.select([fd], [], [], 0.05)[0]:
            try:
                data = os.read(fd, 65536)
            except OSError:
                return
            if not data:
                return
            screen += data


def press(key, wait=0.4):
    os.write(fd, key)
    read(wait)


read(2)
press(b"q", 1.0)  # pula a apresentação da primeira abertura
for tab in range(1, TABS):
    press(RIGHT, 1.0)
    if tab == BACKUP:
        press(ENTER, 2.0)  # o primeiro item é "Criar backup"
press(b"q", 1.0)

done, status = os.waitpid(pid, os.WNOHANG)
if not done:
    os.kill(pid, 9)
    sys.exit("o menu não fechou com q")
if status != 0 or b"panic:" in screen:
    sys.exit(screen[-2000:].decode(errors="replace"))
backups = [
    name
    for _, _, files in os.walk(home)
    for name in files
    if name.endswith(".tar.gz")
]
if not backups:
    sys.exit("o backup não foi criado")
print("backups:", backups)
