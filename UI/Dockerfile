# syntax=docker/dockerfile:1

FROM node:20-alpine

WORKDIR /usr/src/app

# Copy package files first for better layer caching
COPY package*.json ./

# Install dependencies (production only for smaller image)
# If you need dev dependencies, change to: RUN npm ci
RUN npm ci --omit=dev && npm cache clean --force

# Copy application source code
COPY . .

# Expose the port the UI service listens on
EXPOSE 3000

# Run the application
CMD ["node", "app.js"]
