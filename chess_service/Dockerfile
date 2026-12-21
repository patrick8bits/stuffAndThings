FROM python:3.13-alpine3.24

ENV PYTHONUNBUFFERED=1 \
    PYTHONDONTWRITEBYTECODE=1 \
    CHESS_LISTEN_ADDR=0.0.0.0 \
    CHESS_PORT=8001

WORKDIR /app

COPY requirements.txt ./
RUN pip install --no-cache-dir --disable-pip-version-check -r requirements.txt \
    && addgroup -S chess && adduser -S -G chess chess

COPY --chown=chess:chess app.py engine.py ./
USER chess
EXPOSE 8001
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8001/api/chess/health', timeout=3)"
CMD ["python", "app.py"]
