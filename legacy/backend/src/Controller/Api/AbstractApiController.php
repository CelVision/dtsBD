<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Controller\Api;

use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\ServerRequestInterface;
use Yiisoft\DataResponse\DataResponseFactoryInterface;
use Yiisoft\Http\Status;

/**
 * Shared response, request-body, and error helpers for stateless `/api/v2/*` JSON controllers.
 */
abstract class AbstractApiController
{
    public function __construct(
        protected DataResponseFactoryInterface $responseFactory,
    ) {
    }

    /**
     * @param array<string, mixed> $payload
     */
    protected function ok(array $payload, int $status = Status::OK): ResponseInterface
    {
        return $this->responseFactory->createResponse($payload, $status);
    }

    protected function error(string $code, string $message, int $status = Status::BAD_REQUEST, array $extra = []): ResponseInterface
    {
        $body = [
            'error' => [
                'code' => $code,
                'message' => $message,
            ],
        ];
        if ($extra !== []) {
            $body['error']['details'] = $extra;
        }
        return $this->responseFactory->createResponse($body, $status);
    }

    /**
     * @return array<string, mixed>
     */
    protected function parseBody(ServerRequestInterface $request): array
    {
        $parsed = $request->getParsedBody();
        if (is_array($parsed) && $parsed !== []) {
            return $parsed;
        }

        $raw = (string)$request->getBody();
        if ($raw === '') {
            return [];
        }

        $decoded = json_decode($raw, true);
        return is_array($decoded) ? $decoded : [];
    }
}
