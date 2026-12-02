<?php

declare(strict_types=1);

use NMForce\PHPDTS\Middleware\CorsMiddleware;
use Yiisoft\Definitions\DynamicReference;
use Yiisoft\Definitions\Reference;
use Yiisoft\ErrorHandler\Middleware\ErrorCatcher;
use Yiisoft\Middleware\Dispatcher\MiddlewareDispatcher;
use Yiisoft\Router\Middleware\Router;
use Yiisoft\Yii\Http\Handler\NotFoundHandler;

/**
 * Slimmed stateless JSON API middleware pipeline (Session, Csrf, and HTML View layers removed).
 */
return [
    ErrorCatcher::class => [
        'forceContentType()' => ['application/json'],
    ],
    Yiisoft\Yii\Http\Application::class => [
        '__construct()' => [
            'dispatcher' => DynamicReference::to([
                'class' => MiddlewareDispatcher::class,
                'withMiddlewares()' => [
                    [
                        CorsMiddleware::class,
                        ErrorCatcher::class,
                        Router::class,
                    ],
                ],
            ]),
            'fallbackHandler' => Reference::to(NotFoundHandler::class),
        ],
    ],
];
