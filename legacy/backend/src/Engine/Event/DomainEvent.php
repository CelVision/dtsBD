<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Event;

/**
 * Immutable domain event representing a semantic state transition inside a room.
 */
class DomainEvent
{
    private string $type;
    private string $category;
    private int $timestamp;
    private int $roomId;
    private ?int $actorPid;

    /** @var array<string, mixed> */
    private array $payload;

    /**
     * @param string               $type      Dot-delimited event name (e.g. 'actor.moved', 'combat.resolved')
     * @param string               $category  High-level event family ('world', 'actor', 'combat', 'ui')
     * @param array<string, mixed> $payload
     * @param int|null             $actorPid
     * @param int                  $roomId
     * @param int|null             $timestamp
     */
    public function __construct(
        string $type,
        string $category = 'actor',
        array $payload = [],
        ?int $actorPid = null,
        int $roomId = 0,
        ?int $timestamp = null
    ) {
        $this->type = $type;
        $this->category = $category;
        $this->payload = $payload;
        $this->actorPid = $actorPid;
        $this->roomId = $roomId;
        $this->timestamp = $timestamp !== null ? $timestamp : time();
    }

    public function getType(): string
    {
        return $this->type;
    }

    public function getCategory(): string
    {
        return $this->category;
    }

    public function getTimestamp(): int
    {
        return $this->timestamp;
    }

    public function getRoomId(): int
    {
        return $this->roomId;
    }

    public function getActorPid(): ?int
    {
        return $this->actorPid;
    }

    /**
     * @return array<string, mixed>
     */
    public function getPayload(): array
    {
        return $this->payload;
    }

    /**
     * Serialize the event to a protocol-friendly array structure.
     *
     * @return array<string, mixed>
     */
    public function toArray(): array
    {
        return [
            'type' => $this->type,
            'category' => $this->category,
            'timestamp' => $this->timestamp,
            'roomId' => $this->roomId,
            'actorPid' => $this->actorPid,
            'payload' => $this->payload,
        ];
    }
}
