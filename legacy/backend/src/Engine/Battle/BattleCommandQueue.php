<?php

namespace NMForce\PHPDTS\Engine\Battle;

/**
 * Single-room FIFO command queue for lock-free serial settlement (M4.2).
 *
 * Guarantees that concurrent client requests targeting the same room (e.g., two
 * players attempting to pick up the same map item or enter combat simultaneously)
 * are executed strictly one at a time in arrival order inside RAM.
 */
class BattleCommandQueue
{
    /** @var int */
    private $roomId;

    /** @var array<int, array> */
    private $queue = array();

    /** @var bool */
    private $processing = false;

    /** @var int */
    private $processedCount = 0;

    /** @var int */
    private $maxDepth = 0;

    /** @var int */
    private $seq = 0;

    public function __construct(int $roomId)
    {
        $this->roomId = $roomId;
    }

    public function getRoomId(): int
    {
        return $this->roomId;
    }

    /**
     * Enqueue a command envelope into the room's serial execution queue.
     *
     * @param string      $playerName
     * @param array       $params
     * @param string|null $requestId
     * @param array       $meta
     * @return int Assigned monotonic sequence number
     */
    public function enqueue(
        string $playerName,
        array $params,
        ?string $requestId = null,
        array $meta = array()
    ): int {
        $seq = ++$this->seq;
        $this->queue[] = array(
            'seq' => $seq,
            'roomId' => $this->roomId,
            'playerName' => $playerName,
            'params' => $params,
            'requestId' => $requestId !== null ? $requestId : ('seq_' . $seq),
            'meta' => $meta,
            'enqueuedAt' => microtime(true),
        );
        $depth = count($this->queue);
        if ($depth > $this->maxDepth) {
            $this->maxDepth = $depth;
        }
        return $seq;
    }

    /**
     * Execute the next queued command using `$executor($task)` if available.
     *
     * @return array|null Result record (`task` + `result`) or null when empty / already processing
     */
    public function processNext(callable $executor): ?array
    {
        if ($this->processing || empty($this->queue)) {
            return null;
        }
        $this->processing = true;
        $task = array_shift($this->queue);
        try {
            $result = $executor($task);
            $this->processedCount++;
            return array(
                'task' => $task,
                'result' => $result,
            );
        } finally {
            $this->processing = false;
        }
    }

    /**
     * Serially drain all currently queued commands (and any spawned while draining).
     *
     * @return array<int, array>
     */
    public function drain(callable $executor): array
    {
        if ($this->processing) {
            return array();
        }
        $outcomes = array();
        while (!empty($this->queue)) {
            $item = $this->processNext($executor);
            if ($item !== null) {
                $outcomes[] = $item;
            }
        }
        return $outcomes;
    }

    public function size(): int
    {
        return count($this->queue);
    }

    public function isEmpty(): bool
    {
        return empty($this->queue);
    }

    public function isProcessing(): bool
    {
        return $this->processing;
    }

    public function getProcessedCount(): int
    {
        return $this->processedCount;
    }

    public function getMaxDepth(): int
    {
        return $this->maxDepth;
    }

    public function clear(): void
    {
        $this->queue = array();
    }
}
