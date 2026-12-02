<?php

namespace NMForce\PHPDTS\Engine\Battle\Contract;

/**
 * Battle Server -> Platform match settlement & snapshot contract (M4.1).
 *
 * Represents either an incremental persistence checkpoint or a completed match
 * settlement summary produced from an in-memory RoomInstance.
 */
class SettleMatchPayload
{
    /** @var int */
    private $roomId;

    /** @var int */
    private $gameNum;

    /** @var int */
    private $finalGameState;

    /** @var int */
    private $winMode;

    /** @var string */
    private $winner;

    /** @var int */
    private $startTime;

    /** @var int */
    private $endTime;

    /** @var int */
    private $validNum;

    /** @var int */
    private $aliveNum;

    /** @var int */
    private $deathNum;

    /** @var array */
    private $gameRow;

    /** @var array */
    private $playerSummaries;

    /** @var array */
    private $dirtySummary;

    /** @var int */
    private $settledAt;

    public function __construct(
        int $roomId,
        int $gameNum,
        int $finalGameState,
        int $winMode = 0,
        string $winner = '',
        int $startTime = 0,
        int $endTime = 0,
        int $validNum = 0,
        int $aliveNum = 0,
        int $deathNum = 0,
        array $gameRow = array(),
        array $playerSummaries = array(),
        array $dirtySummary = array(),
        int $settledAt = 0
    ) {
        if ($roomId < 0) {
            throw new \InvalidArgumentException('roomId must be non-negative.');
        }
        $this->roomId = $roomId;
        $this->gameNum = $gameNum;
        $this->finalGameState = $finalGameState;
        $this->winMode = $winMode;
        $this->winner = $winner;
        $this->startTime = $startTime;
        $this->endTime = $endTime;
        $this->validNum = $validNum;
        $this->aliveNum = $aliveNum;
        $this->deathNum = $deathNum;
        $this->gameRow = $gameRow;
        $this->playerSummaries = array_values($playerSummaries);
        $this->dirtySummary = $dirtySummary;
        $this->settledAt = $settledAt > 0 ? $settledAt : time();
    }

    public static function fromArray(array $data): self
    {
        return new self(
            isset($data['roomId']) ? (int)$data['roomId'] : 0,
            isset($data['gameNum']) ? (int)$data['gameNum'] : 0,
            isset($data['finalGameState']) ? (int)$data['finalGameState'] : 0,
            isset($data['winMode']) ? (int)$data['winMode'] : 0,
            isset($data['winner']) ? (string)$data['winner'] : '',
            isset($data['startTime']) ? (int)$data['startTime'] : 0,
            isset($data['endTime']) ? (int)$data['endTime'] : 0,
            isset($data['validNum']) ? (int)$data['validNum'] : 0,
            isset($data['aliveNum']) ? (int)$data['aliveNum'] : 0,
            isset($data['deathNum']) ? (int)$data['deathNum'] : 0,
            isset($data['gameRow']) && is_array($data['gameRow']) ? $data['gameRow'] : array(),
            isset($data['playerSummaries']) && is_array($data['playerSummaries']) ? $data['playerSummaries'] : array(),
            isset($data['dirtySummary']) && is_array($data['dirtySummary']) ? $data['dirtySummary'] : array(),
            isset($data['settledAt']) ? (int)$data['settledAt'] : 0
        );
    }

    public static function fromJson(string $json): self
    {
        $decoded = json_decode($json, true);
        if (!is_array($decoded)) {
            throw new \InvalidArgumentException('Invalid SettleMatchPayload JSON.');
        }
        return self::fromArray($decoded);
    }

    public function toArray(): array
    {
        return array(
            'contract' => 'SettleMatchPayload',
            'version' => 1,
            'roomId' => $this->roomId,
            'gameNum' => $this->gameNum,
            'finalGameState' => $this->finalGameState,
            'winMode' => $this->winMode,
            'winner' => $this->winner,
            'startTime' => $this->startTime,
            'endTime' => $this->endTime,
            'validNum' => $this->validNum,
            'aliveNum' => $this->aliveNum,
            'deathNum' => $this->deathNum,
            'gameRow' => $this->gameRow,
            'playerSummaries' => $this->playerSummaries,
            'dirtySummary' => $this->dirtySummary,
            'settledAt' => $this->settledAt,
        );
    }

    public function toJson(): string
    {
        $encoded = json_encode($this->toArray(), JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);
        return $encoded !== false ? $encoded : '{}';
    }

    public function getRoomId(): int
    {
        return $this->roomId;
    }

    public function getGameNum(): int
    {
        return $this->gameNum;
    }

    public function getFinalGameState(): int
    {
        return $this->finalGameState;
    }

    public function getWinMode(): int
    {
        return $this->winMode;
    }

    public function getWinner(): string
    {
        return $this->winner;
    }

    public function getStartTime(): int
    {
        return $this->startTime;
    }

    public function getEndTime(): int
    {
        return $this->endTime;
    }

    public function getValidNum(): int
    {
        return $this->validNum;
    }

    public function getAliveNum(): int
    {
        return $this->aliveNum;
    }

    public function getDeathNum(): int
    {
        return $this->deathNum;
    }

    public function getGameRow(): array
    {
        return $this->gameRow;
    }

    public function getPlayerSummaries(): array
    {
        return $this->playerSummaries;
    }

    public function getDirtySummary(): array
    {
        return $this->dirtySummary;
    }

    public function isMatchEnded(): bool
    {
        return $this->finalGameState === 0;
    }

    public function getSettledAt(): int
    {
        return $this->settledAt;
    }
}
