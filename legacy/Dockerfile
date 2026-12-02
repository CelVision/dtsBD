FROM node:22-alpine AS frontend_builder
WORKDIR /workspace
COPY contracts ./contracts
COPY frontend ./frontend
WORKDIR /workspace/frontend
RUN if [ -f package-lock.json ]; then npm ci; else npm install --no-audit --no-fund; fi \
    && npm run build

FROM composer:2 AS backend_deps
WORKDIR /app/backend
COPY backend/composer.json backend/composer.lock ./
RUN composer install --no-dev --no-scripts --no-autoloader --ignore-platform-req=ext-pdo_mysql

FROM php:8.1-fpm
RUN docker-php-ext-install mysqli pdo_mysql sockets

WORKDIR /mnt/dts
COPY ./ /mnt/dts
COPY --from=backend_deps /app/backend/vendor /mnt/dts/backend/vendor
COPY --from=frontend_builder /workspace/backend/public/app /mnt/dts/backend/public/app
RUN cd /mnt/dts/backend && php -r "copy('https://getcomposer.org/installer', 'composer-setup.php');" && php composer-setup.php --install-dir=/usr/local/bin --filename=composer && rm composer-setup.php \
    && composer dump-autoload --no-dev --optimize --classmap-authoritative \
    && rm -f /usr/local/bin/composer \
    && chmod -R 775 /mnt/dts/backend/gamedata /mnt/dts/backend/public/records /mnt/dts/backend/runtime
COPY ./nginx /nginx
