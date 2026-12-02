<?php

declare(strict_types=1);

use NMForce\PHPDTS\Controller\Api\AdminController;
use NMForce\PHPDTS\Controller\Api\AuthController;
use NMForce\PHPDTS\Controller\Api\ConfigController;
use NMForce\PHPDTS\Controller\Api\GameEntryController;
use NMForce\PHPDTS\Controller\Api\GameRestController;
use NMForce\PHPDTS\Controller\Api\LobbyController;
use NMForce\PHPDTS\Controller\Api\UserController;
use NMForce\PHPDTS\Controller\HomeController;
use Yiisoft\DataResponse\Middleware\FormatDataResponseAsJson;
use Yiisoft\Router\Group;
use Yiisoft\Router\Route;

return [
    Group::create()
        ->middleware(FormatDataResponseAsJson::class)
        ->routes(
            Route::get('[/]')
                ->action([HomeController::class, 'index'])
                ->name('api/root'),
            Group::create('/api/v2')
                ->routes(
                    Route::get('/health')
                        ->action([HomeController::class, 'index'])
                        ->name('api/v2/health'),

                    // Read-only configuration dictionaries (cached with ETag)
                    Route::get('/config')
                        ->action([ConfigController::class, 'index'])
                        ->name('api/v2/config/index'),
                    Route::get('/config/maps')
                        ->action([ConfigController::class, 'maps'])
                        ->name('api/v2/config/maps'),
                    Route::get('/config/maps/{id:\d+}')
                        ->action([ConfigController::class, 'map'])
                        ->name('api/v2/config/map'),
                    Route::get('/config/{domain}')
                        ->action([ConfigController::class, 'domain'])
                        ->name('api/v2/config/domain'),

                    // Authentication (Bearer Token + Legacy Cookie dual-mode)
                    Route::post('/auth/login')
                        ->action([AuthController::class, 'login'])
                        ->name('api/v2/auth/login'),
                    Route::post('/auth/register')
                        ->action([AuthController::class, 'register'])
                        ->name('api/v2/auth/register'),
                    Route::post('/auth/logout')
                        ->action([AuthController::class, 'logout'])
                        ->name('api/v2/auth/logout'),
                    Route::get('/auth/me')
                        ->action([AuthController::class, 'me'])
                        ->name('api/v2/auth/me'),

                    // User profile, daily challenges & private messages
                    Route::get('/user/profile')
                        ->action([UserController::class, 'profile'])
                        ->name('api/v2/user/profile'),
                    Route::put('/user/profile')
                        ->action([UserController::class, 'updateProfile'])
                        ->name('api/v2/user/profile/update'),
                    Route::post('/user/daily/refresh')
                        ->action([UserController::class, 'refreshDaily'])
                        ->name('api/v2/user/daily/refresh'),
                    Route::get('/game/entry')
                        ->action([GameEntryController::class, 'show'])
                        ->name('api/v2/game/entry/show'),
                    Route::post('/game/entry')
                        ->action([GameEntryController::class, 'enter'])
                        ->name('api/v2/game/entry/enter'),
                    Route::get('/game/session')
                        ->action([GameRestController::class, 'session'])
                        ->name('api/v2/game/session'),
                    Route::get('/game/chat')
                        ->action([GameRestController::class, 'chat'])
                        ->name('api/v2/game/chat/get'),
                    Route::post('/game/chat')
                        ->action([GameRestController::class, 'chat'])
                        ->name('api/v2/game/chat/post'),
                    Route::get('/game/end')
                        ->action([GameRestController::class, 'end'])
                        ->name('api/v2/game/end'),
                    Route::get('/messages')
                        ->action([UserController::class, 'messages'])
                        ->name('api/v2/messages/list'),
                    Route::post('/messages/read')
                        ->action([UserController::class, 'readMessages'])
                        ->name('api/v2/messages/read'),
                    Route::post('/messages/delete')
                        ->action([UserController::class, 'deleteMessages'])
                        ->name('api/v2/messages/delete'),
                    Route::post('/messages/recover')
                        ->action([UserController::class, 'recoverMessages'])
                        ->name('api/v2/messages/recover'),

                    // Lobby, records & room lifecycle
                    Route::get('/lobby/state')
                        ->action([LobbyController::class, 'state'])
                        ->name('api/v2/lobby/state'),
                    Route::get('/lobby/news')
                        ->action([LobbyController::class, 'news'])
                        ->name('api/v2/lobby/news'),
                    Route::get('/lobby/alive')
                        ->action([LobbyController::class, 'alive'])
                        ->name('api/v2/lobby/alive'),
                    Route::get('/lobby/rank')
                        ->action([LobbyController::class, 'rank'])
                        ->name('api/v2/lobby/rank'),
                    Route::get('/lobby/winners')
                        ->action([LobbyController::class, 'winners'])
                        ->name('api/v2/lobby/winners'),
                    Route::get('/lobby/map')
                        ->action([LobbyController::class, 'map'])
                        ->name('api/v2/lobby/map'),
                    Route::post('/rooms')
                        ->action([LobbyController::class, 'createRoom'])
                        ->name('api/v2/rooms/create'),
                    Route::post('/rooms/{id:\d+}/join')
                        ->action([LobbyController::class, 'joinRoom'])
                        ->name('api/v2/rooms/join'),
                    Route::post('/rooms/{id:\d+}/leave')
                        ->action([LobbyController::class, 'leaveRoom'])
                        ->name('api/v2/rooms/leave'),
                    Route::post('/rooms/{id:\d+}/close')
                        ->action([LobbyController::class, 'closeRoom'])
                        ->name('api/v2/rooms/close'),

                    // Admin REST status (requires groupid >= 9)
                    Route::get('/admin/status')
                        ->action([AdminController::class, 'status'])
                        ->name('api/v2/admin/status'),
                ),
        ),
];
