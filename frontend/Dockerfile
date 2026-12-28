# Stage 1: Build the Angular app
FROM node:22-alpine AS build
WORKDIR /app

# Install dependencies first for better layer caching
COPY package*.json ./
RUN npm ci

# Copy source code and build
COPY . .
RUN npm run build -- --configuration=production

# Stage 2: Serve with Nginx
FROM nginx:alpine

# Copy custom Nginx config (optional, for Angular routing)
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Replace <your-app-name> with the project name in your angular.json
# Note: Recent Angular versions output static files to dist/<project-name>/browser
COPY --from=build /app/dist/frontend/browser /usr/share/nginx/html

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]