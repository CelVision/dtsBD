<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Middleware;

use Psr\Http\Message\ResponseFactoryInterface;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Psr\Http\Server\MiddlewareInterface;
use Psr\Http\Server\RequestHandlerInterface;
use Yiisoft\Http\Status;

/**
 * Optional CORS middleware for decoupled frontend origins.
 *
 * Inactive unless `CORS_ALLOWED_ORIGINS` is set (comma-separated origins or `*`),
 * keeping same-origin deployments free of unnecessary preflight overhead.
 */
final class CorsMiddleware implements MiddlewareInterface
{
    /** @var array<int, string> */
    private array $allowedOrigins;

    public function __construct(
        private ResponseFactoryInterface $responseFactory,
        ?string $allowedOrigins = null,
    ) {
        $raw = $allowedOrigins ?? (string)($_ENV['CORS_ALLOWED_ORIGINS'] ?? $_SERVER['CORS_ALLOWED_ORIGINS'] ?? '');
        $parsed = array_filter(array_map('trim', explode(',', $raw)), static fn (string $v): bool => $v !== '');
        $this->allowedOrigins = array_values($parsed);
    }

    public function process(ServerRequestInterface $request, RequestHandlerInterface $handler): ResponseInterface
    {
        if ($this->allowedOrigins === []) {
            return $handler->handle($request);
        }

        $origin = trim($request->getHeaderLine('Origin'));
        $allowOrigin = $this->resolveAllowOrigin($origin);

        if (strtoupper($request->getMethod()) === 'OPTIONS') {
            $preflight = $this->responseFactory->createResponse(Status::NO_CONTENT);
            return $allowOrigin !== '' ? $this->applyCorsHeaders($preflight, $allowOrigin) : $preflight;
        }

        $response = $handler->handle($request);
        if ($allowOrigin === '') {
            return $response;
        }

        return $this->applyCorsHeaders($response, $allowOrigin);
    }

    private function resolveAllowOrigin(string $origin): string
    {
        if (in_array('*', $this->allowedOrigins, true)) {
            return $origin !== '' ? $origin : '*';
        }
        if ($origin !== '' && in_array($origin, $this->allowedOrigins, true)) {
            return $origin;
        }
        return '';
    }

    private function applyCorsHeaders(ResponseInterface $response, string $allowOrigin): ResponseInterface
    {
        $response = $response
            ->withHeader('Access-Control-Allow-Origin', $allowOrigin)
            ->withHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS')
            ->withHeader('Access-Control-Allow-Headers', 'Authorization, Content-Type, X-Protocol, If-None-Match')
            ->withHeader('Access-Control-Max-Age', '600')
            ->withAddedHeader('Vary', 'Origin');

        if ($allowOrigin !== '*') {
            $response = $response->withHeader('Access-Control-Allow-Credentials', 'true');
        }

        return $response;
    }
}
