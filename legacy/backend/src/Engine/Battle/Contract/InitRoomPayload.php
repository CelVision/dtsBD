<?php

namespace NMForce\PHPDTS\Engine\Battle\Contract;

/**
 * Platform -> Battle Server room initialization contract (M4.1).
 *
 * Encapsulates the full room state snapshot required to hydrate an isolated
 * in-memory RoomInstance without requiring continuous SQL reads during combat.
 */
class InitRoomPayload
{
    /** @var int */
    private $roomId;

    /** @var int */
    private $gameCfg;

    /** @var int */
    private $roomResourceId;

    /** @var int */
    private $gameNum;

    /** @var int */
    private $gameState;

    /** @var array */
    private $gameRow;

    /** @var array */
    private $players;

    /** @var array */
    private $mapItems;

    /** @var array */
    private $mapTraps;

    /** @var array */
    private $pendingLogs;

    /** @var int */
    private $issuedAt;

    /** @var array */
    private $meta;

    public function __construct(
        int $roomId,
        int $gameCfg,
        int $roomResourceId,
        int $gameNum,
        int $gameState,
        array $gameRow = array(),
        array $players = array(),
        array $mapItems = array(),
        array $mapTraps = array(),
        array $pendingLogs = array(),
        int $issuedAt = 0,
        array $meta = array()
    ) {
        if ($roomId < 0) {
            throw new \InvalidArgumentException('roomId must be non-negative.');
        }
        $this->roomId = $roomId;
        $this->gameCfg = $gameCfg > 0 ? $gameCfg : 1;
        $this->roomResourceId = $roomResourceId >= 0 ? $roomResourceId : $roomId;
        $this->gameNum = $gameNum;
        $this->gameState = $gameState;
        $this->gameRow = $gameRow;
        $this->players = array_values($players);
        $this->mapItems = array_values($mapItems);
        $this->mapTraps = array_values($mapTraps);
        $this->pendingLogs = array_values($pendingLogs);
        $this->issuedAt = $issuedAt > 0 ? $issuedAt : time();
        $this->meta = $meta;
    }

    public static function fromRoomData(
        int $roomId,
        array $gameRow,
        array $players = array(),
        array $mapItems = array(),
        array $mapTraps = array(),
        array $pendingLogs = array(),
        array $meta = array()
    ): self {
        $gameCfg = isset($gameRow['gamecfg']) ? (int)$gameRow['gamecfg'] : (isset($meta['gameCfg']) ? (int)$meta['gameCfg'] : 1);
        $roomResourceId = isset($meta['roomResourceId']) ? (int)$meta['roomResourceId'] : $roomId;
        $gameNum = isset($gameRow['gamenum']) ? (int)$gameRow['gamenum'] : 0;
        $gameState = isset($gameRow['gamestate']) ? (int)$gameRow['gamestate'] : 0;

        return new self(
            $roomId,
            $gameCfg,
            $roomResourceId,
            $gameNum,
            $gameState,
            $gameRow,
            $players,
            $mapItems,
            $mapTraps,
            $pendingLogs,
            time(),
            $meta
        );
    }

    public static function fromArray(array $data): self
    {
        return new self(
            isset($data['roomId']) ? (int)$data['roomId'] : 0,
            isset($data['gameCfg']) ? (int)$data['gameCfg'] : 1,
            isset($data['roomResourceId']) ? (int)$data['roomResourceId'] : (isset($data['roomId']) ? (int)$data['roomId'] : 0),
            isset($data['gameNum']) ? (int)$data['gameNum'] : 0,
            isset($data['gameState']) ? (int)$data['gameState'] : 0,
            isset($data['gameRow']) && is_array($data['gameRow']) ? $data['gameRow'] : array(),
            isset($data['players']) && is_array($data['players']) ? $data['players'] : array(),
            isset($data['mapItems']) && is_array($data['mapItems']) ? $data['mapItems'] : array(),
            isset($data['mapTraps']) && is_array($data['mapTraps']) ? $data['mapTraps'] : array(),
            isset($data['pendingLogs']) && is_array($data['pendingLogs']) ? $data['pendingLogs'] : array(),
            isset($data['issuedAt']) ? (int)$data['issuedAt'] : 0,
            isset($data['meta']) && is_array($data['meta']) ? $data['meta'] : array()
        );
    }

    public static function fromJson(string $json): self
    {
        $decoded = json_decode($json, true);
        if (!is_array($decoded)) {
            throw new \InvalidArgumentException('Invalid InitRoomPayload JSON.');
        }
        return self::fromArray($decoded);
    }

    public function toArray(): array
    {
        return array(
            'contract' => 'InitRoomPayload',
            'version' => 1,
            'roomId' => $this->roomId,
            'gameCfg' => $this->gameCfg,
            'roomResourceId' => $this->roomResourceId,
            'gameNum' => $this->gameNum,
            'gameState' => $this->gameState,
            'gameRow' => $this->gameRow,
            'players' => $this->players,
            'mapItems' => $this->mapItems,
            'mapTraps' => $this->mapTraps,
            'pendingLogs' => $this->pendingLogs,
            'issuedAt' => $this->issuedAt,
            'meta' => $this->meta,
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

    public function getGameCfg(): int
    {
        return $this->gameCfg;
    }

    public function getRoomResourceId(): int
    {
        return $this->roomResourceId;
    }

    public function getGameNum(): int
    {
        return $this->gameNum;
    }

    public function getGameState(): int
    {
        return $this->gameState;
    }

    public function getGameRow(): array
    {
        return $this->gameRow;
    }

    public function getPlayers(): array
    {
        return $this->players;
    }

    public function getMapItems(): array
    {
        return $this->mapItems;
    }

    public function getMapTraps(): array
    {
        return $this->mapTraps;
    }

    public function getPendingLogs(): array
    {
        return $this->pendingLogs;
    }

    public function getIssuedAt(): int
    {
        return $this->issuedAt;
    }

    public function getMeta(): array
    {
        return $this->meta;
    }
}
