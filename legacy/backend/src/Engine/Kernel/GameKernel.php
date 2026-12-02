<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Kernel;

use NMForce\PHPDTS\Engine\Bridge\LegacyBridge;
use NMForce\PHPDTS\Engine\Event\EventBus;
use NMForce\PHPDTS\Engine\Event\GameLogger;
use NMForce\PHPDTS\Engine\State\ActorRepository;
use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Coordinates the active room context, actor repository, event bus, and primary actor lifecycle.
 */
class GameKernel
{
    private static ?GameKernel $instance = null;

    private ?RoomContext $currentRoom = null;
    private ?ActorRepository $actorRepo = null;
    private ?ActorState $primaryActor = null;
    private ?EventBus $eventBus = null;
    private ?GameLogger $logger = null;

    private function __construct()
    {
    }

    public static function instance(): GameKernel
    {
        if (self::$instance === null) {
            self::$instance = new self();
        }
        return self::$instance;
    }

    public static function reset(): void
    {
        self::$instance = null;
    }

    public function currentRoom(): RoomContext
    {
        if ($this->currentRoom === null) {
            $room = new RoomContext();
            LegacyBridge::bindRoomToGlobals($room);
            $this->currentRoom = $room;
        } elseif ($this->currentRoom->isBridgedToGlobals()) {
            $this->currentRoom->syncConfigRepoFromStore();
        }
        return $this->currentRoom;
    }

    public function setCurrentRoom(RoomContext $room): void
    {
        $this->currentRoom = $room;
        $this->actorRepo = new ActorRepository($room);
    }

    public function bootRoomFromGlobals(): RoomContext
    {
        $room = $this->currentRoom();
        LegacyBridge::bindRoomToGlobals($room);
        return $room;
    }

    public function actorRepository(): ActorRepository
    {
        $room = $this->currentRoom();
        if ($this->actorRepo === null) {
            $this->actorRepo = new ActorRepository($room);
        }
        return $this->actorRepo;
    }

    public function bootActorFromPdata(array &$pdata): ActorState
    {
        $actor = new ActorState($pdata);
        LegacyBridge::bindActorToGlobals($actor, $pdata);
        $this->primaryActor = $actor;
        return $actor;
    }

    public function primaryActor(): ?ActorState
    {
        return $this->primaryActor;
    }

    public function events(): EventBus
    {
        if ($this->eventBus === null) {
            $this->eventBus = new EventBus();
        }
        $roomId = $this->currentRoom !== null
            ? $this->currentRoom->getRoomId()
            : (isset($GLOBALS['groomid']) ? (int)$GLOBALS['groomid'] : 0);
        $this->eventBus->setDefaultRoomId($roomId);
        return $this->eventBus;
    }

    public function logger(): GameLogger
    {
        if ($this->logger === null) {
            $this->logger = new GameLogger();
        }
        return $this->logger;
    }
}
