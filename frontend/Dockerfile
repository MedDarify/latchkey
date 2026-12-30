# syntax=docker/dockerfile:1
FROM node:24-alpine AS base
WORKDIR /app
# Where the back end is. The build needs it, because Next.js then fixes where /api/* is passed on to, and the running
# server needs it to ask for the towns and homes that are in a page from the start.
ARG API_URL=http://gateway:5100
ENV NEXT_TELEMETRY_DISABLED=1 API_URL=${API_URL}

FROM base AS deps
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

# Lint, types and unit tests. Jenkins builds this stage and runs it.
FROM deps AS check
ENV CI=true
COPY . .
CMD ["npm", "run", "check"]

FROM deps AS build
COPY . .
RUN npm run build

FROM base
ENV NODE_ENV=production PORT=3000 HOSTNAME=0.0.0.0
COPY --from=build /app/public ./public
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
USER node
EXPOSE 3000
CMD ["node", "server.js"]
