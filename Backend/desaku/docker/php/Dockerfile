FROM php:8.4-fpm

ARG HOST_UID=1000
ARG HOST_GID=1000

RUN apt-get update && apt-get install -y --no-install-recommends \
        git unzip curl ca-certificates \
        libzip-dev libpng-dev libjpeg-dev libfreetype6-dev libicu-dev \
    && docker-php-ext-configure gd --with-freetype --with-jpeg \
    && docker-php-ext-install -j"$(nproc)" pdo_mysql gd zip intl bcmath exif pcntl opcache \
    && pecl install redis && docker-php-ext-enable redis \
    && rm -rf /var/lib/apt/lists/* /tmp/pear

COPY --from=composer:2 /usr/bin/composer /usr/bin/composer

# php.ini versi production (display_errors mati, expose_php mati), lalu ditimpa local.ini
RUN mv "$PHP_INI_DIR/php.ini-production" "$PHP_INI_DIR/php.ini"
COPY local.ini $PHP_INI_DIR/conf.d/zz-local.ini
COPY www.conf /usr/local/etc/php-fpm.d/www.conf

# User sama dengan user WSL, supaya file hasil container bukan milik root
RUN groupadd -o -g ${HOST_GID} laravel && useradd -o -m -u ${HOST_UID} -g laravel laravel

WORKDIR /var/www/html
EXPOSE 9000
CMD ["php-fpm"]
