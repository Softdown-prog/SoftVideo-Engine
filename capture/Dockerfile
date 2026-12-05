FROM node:24-bookworm-slim
ENV PLAYWRIGHT_BROWSERS_PATH=/opt/playwright
WORKDIR /app
COPY capture/package.json ./
RUN npm install --ignore-scripts --no-audit --no-fund && \
    npx playwright install --with-deps chromium && \
    apt-get update && apt-get install -y --no-install-recommends ffmpeg ca-certificates && \
    rm -rf /var/lib/apt/lists/* /root/.npm && \
    chmod -R a+rX /opt/playwright /app/node_modules && \
    install -d -o node -g node -m 0700 /output
COPY capture/*.mjs ./
USER node
ENTRYPOINT ["node"]
CMD ["cli.mjs"]
