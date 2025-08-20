# Use the official Alpine image as base
FROM alpine:latest

# Install Wine and dependencies in a single layer to reduce image size
RUN apk update && apk add --no-cache \
    wine \
    ca-certificates \
    libc6-compat \
    bash \
    && rm -rf /var/cache/apk/*

# Set Wine to non-GUI mode
ENV DISPLAY=:0

# Create a non-root user and group
RUN addgroup -S winegroup && adduser -S wineuser -G winegroup

# Set the working directory
WORKDIR /app

# Copy your .exe, .env, and mtmanapi.dll files into the container
COPY mt4-pumping-api.exe ./
COPY .env ./
COPY mtmanapi.dll ./

# Change ownership of the application files to the non-root user
RUN chown -R wineuser:winegroup /app

# Set the user for running the Wine process
USER wineuser

# Run the .exe with Wine
CMD ["wine", "mt4-pumping-api.exe"]
