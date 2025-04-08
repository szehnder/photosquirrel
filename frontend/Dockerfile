FROM node:20-alpine

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm install

# Copy source code
COPY . .

# Create necessary directories
RUN mkdir -p .svelte-kit

# Expose port 5173 (Vite's default dev server port)
EXPOSE 5173

# Run the development server
CMD ["npm", "run", "dev", "--", "--host"] 