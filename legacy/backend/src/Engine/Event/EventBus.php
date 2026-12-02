<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Event;

/**
 * Per-request / per-tick event collector and synchronous dispatcher.
 */
class EventBus
{
    /** @var DomainEvent[] */
    private array $events = [];

    /** @var array<string, callable[]> */
    private array $listeners = [];

    /** @var callable[] */
    private array $wildcardListeners = [];

    private int $defaultRoomId = 0;

    public function setDefaultRoomId(int $roomId): void
    {
        $this->defaultRoomId = $roomId;
    }

    public function getDefaultRoomId(): int
    {
        return $this->defaultRoomId;
    }

    public function emit(DomainEvent $event): DomainEvent
    {
        $this->events[] = $event;

        $type = $event->getType();
        if (!empty($this->listeners[$type])) {
            foreach ($this->listeners[$type] as $listener) {
                $listener($event);
            }
        }
        foreach ($this->wildcardListeners as $listener) {
            $listener($event);
        }

        return $event;
    }

    /**
     * Construct and emit a DomainEvent using kernel/global context defaults when omitted.
     *
     * @param string               $type
     * @param string               $category
     * @param array<string, mixed> $payload
     * @param int|null             $actorPid
     * @param int|null             $roomId
     * @param int|null             $timestamp
     */
    public function emitEvent(
        string $type,
        string $category = 'actor',
        array $payload = [],
        ?int $actorPid = null,
        ?int $roomId = null,
        ?int $timestamp = null
    ): DomainEvent {
        $resolvedRoomId = $roomId !== null
            ? $roomId
            : (isset($GLOBALS['groomid']) ? (int)$GLOBALS['groomid'] : $this->defaultRoomId);
        $resolvedTime = $timestamp !== null
            ? $timestamp
            : (isset($GLOBALS['now']) ? (int)$GLOBALS['now'] : time());

        return $this->emit(new DomainEvent(
            $type,
            $category,
            $payload,
            $actorPid,
            $resolvedRoomId,
            $resolvedTime
        ));
    }

    public function subscribe(string $type, callable $listener): void
    {
        $this->listeners[$type][] = $listener;
    }

    public function subscribeAll(callable $listener): void
    {
        $this->wildcardListeners[] = $listener;
    }

    /**
     * @return DomainEvent[]
     */
    public function getEvents(): array
    {
        return $this->events;
    }

    /**
     * @return array<int, array<string, mixed>>
     */
    public function getEventsAsArray(): array
    {
        $out = [];
        foreach ($this->events as $event) {
            $out[] = $event->toArray();
        }
        return $out;
    }

    public function clear(): void
    {
        $this->events = [];
    }
}
