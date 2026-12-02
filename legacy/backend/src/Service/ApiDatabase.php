<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Service;

use mysqli;
use mysqli_stmt;
use PDO;
use PDOStatement;
use RuntimeException;

/**
 * Parameterized MySQL database gateway for the stateless Yii3 REST API.
 *
 * Uses PDO MySQL when `ext-pdo_mysql` is enabled and seamlessly falls back to prepared `ext-mysqli`
 * statements when only `ext-mysqli` is present in the PHP 8.1 runtime.
 */
final class ApiDatabase
{
    private ?PDO $pdo = null;
    private ?mysqli $mysqli = null;

    /** @var callable|null */
    private $mockHandler = null;

    public function __construct(
        private string $host,
        private string $databaseName,
        private string $username,
        private string $password,
        private int $port = 3306,
        private string $charset = 'utf8mb4',
        private string $tablePrefix = 'acbra3_',
    ) {
    }

    /**
     * Create an in-memory/mocked database instance for isolated controller tests.
     *
     * @param callable(string, string, array<int, mixed>): mixed $handler Receives `(op, sql, params)`
     */
    public static function createMock(callable $handler, string $tablePrefix = 'acbra3_'): self
    {
        $db = new self('127.0.0.1', 'test', 'test', '', 3306, 'utf8mb4', $tablePrefix);
        $db->mockHandler = $handler;
        return $db;
    }

    public function getTablePrefix(): string
    {
        return $this->tablePrefix;
    }

    public function table(string $suffix): string
    {
        $clean = preg_replace('/[^a-zA-Z0-9_]/', '', $suffix) ?? '';
        return $this->tablePrefix . $clean;
    }

    public function roomTable(int $roomId, string $suffix): string
    {
        $clean = preg_replace('/[^a-zA-Z0-9_]/', '', $suffix) ?? '';
        if ($roomId > 0) {
            return $this->tablePrefix . 's' . $roomId . '_' . $clean;
        }
        return $this->tablePrefix . $clean;
    }

    /**
     * @param array<int, mixed> $params
     * @return array<int, array<string, mixed>>
     */
    public function fetchAll(string $sql, array $params = []): array
    {
        if ($this->mockHandler !== null) {
            $res = ($this->mockHandler)('fetchAll', $sql, $params);
            return is_array($res) ? $res : [];
        }

        if ($this->usePdo()) {
            $stmt = $this->prepareAndExecutePdo($sql, $params);
            $rows = $stmt->fetchAll(PDO::FETCH_ASSOC);
            return is_array($rows) ? $rows : [];
        }

        $stmt = $this->prepareMysqli($sql, $params);
        $stmt->execute();
        $result = $stmt->get_result();
        $rows = [];
        if ($result !== false) {
            while ($row = $result->fetch_assoc()) {
                $rows[] = $row;
            }
            $result->free();
        }
        $stmt->close();
        return $rows;
    }

    /**
     * @param array<int, mixed> $params
     * @return array<string, mixed>|null
     */
    public function fetchOne(string $sql, array $params = []): ?array
    {
        if ($this->mockHandler !== null) {
            $res = ($this->mockHandler)('fetchOne', $sql, $params);
            return is_array($res) ? $res : null;
        }

        $rows = $this->fetchAll($sql, $params);
        return $rows[0] ?? null;
    }

    /**
     * @param array<int, mixed> $params
     */
    public function fetchScalar(string $sql, array $params = []): int|string|float|null
    {
        if ($this->mockHandler !== null) {
            return ($this->mockHandler)('fetchScalar', $sql, $params);
        }

        $row = $this->fetchOne($sql, $params);
        if ($row === null || $row === []) {
            return null;
        }
        $first = reset($row);
        return is_scalar($first) ? $first : null;
    }

    /**
     * @param array<int, mixed> $params
     */
    public function execute(string $sql, array $params = []): int
    {
        if ($this->mockHandler !== null) {
            return (int)($this->mockHandler)('execute', $sql, $params);
        }

        if ($this->usePdo()) {
            $stmt = $this->prepareAndExecutePdo($sql, $params);
            return $stmt->rowCount();
        }

        $stmt = $this->prepareMysqli($sql, $params);
        $stmt->execute();
        $affected = $stmt->affected_rows;
        $stmt->close();
        return $affected;
    }

    /**
     * @param array<string, mixed> $data
     */
    public function insert(string $table, array $data): int
    {
        if ($data === []) {
            return 0;
        }
        $columns = array_map(static fn (string $k): string => '`' . str_replace('`', '', $k) . '`', array_keys($data));
        $placeholders = implode(', ', array_fill(0, count($data), '?'));
        $sql = sprintf('INSERT INTO `%s` (%s) VALUES (%s)', str_replace('`', '', $table), implode(', ', $columns), $placeholders);
        return $this->execute($sql, array_values($data));
    }

    /**
     * @param array<string, mixed> $data
     * @param array<int, mixed> $whereParams
     */
    public function update(string $table, array $data, string $whereSql, array $whereParams = []): int
    {
        if ($data === []) {
            return 0;
        }
        $sets = [];
        foreach (array_keys($data) as $col) {
            $sets[] = '`' . str_replace('`', '', $col) . '` = ?';
        }
        $sql = sprintf(
            'UPDATE `%s` SET %s WHERE %s',
            str_replace('`', '', $table),
            implode(', ', $sets),
            $whereSql
        );
        return $this->execute($sql, array_merge(array_values($data), array_values($whereParams)));
    }

    public function getActiveDriverName(): string
    {
        if ($this->mockHandler !== null) {
            return 'mock';
        }
        return $this->usePdo() ? 'pdo_mysql' : 'mysqli';
    }

    private function usePdo(): bool
    {
        return extension_loaded('pdo_mysql');
    }

    private function pdo(): PDO
    {
        if ($this->pdo === null) {
            $dsn = sprintf(
                'mysql:host=%s;port=%d;dbname=%s;charset=%s',
                $this->host,
                $this->port,
                $this->databaseName,
                $this->charset
            );
            $this->pdo = new PDO($dsn, $this->username, $this->password, [
                PDO::ATTR_ERRMODE => PDO::ERRMODE_EXCEPTION,
                PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
            ]);
        }
        return $this->pdo;
    }

    /**
     * Bind parameters with explicit PDO types so LIMIT/OFFSET integers are never quoted as strings.
     *
     * @param array<int, mixed> $params
     */
    private function prepareAndExecutePdo(string $sql, array $params): PDOStatement
    {
        $stmt = $this->pdo()->prepare($sql);
        foreach (array_values($params) as $idx => $val) {
            if (is_int($val) || is_bool($val)) {
                $stmt->bindValue($idx + 1, (int)$val, PDO::PARAM_INT);
            } elseif ($val === null) {
                $stmt->bindValue($idx + 1, null, PDO::PARAM_NULL);
            } else {
                $stmt->bindValue($idx + 1, (string)$val, PDO::PARAM_STR);
            }
        }
        $stmt->execute();
        return $stmt;
    }

    /**
     * @param array<int, mixed> $params
     */
    private function prepareMysqli(string $sql, array $params): mysqli_stmt
    {
        if ($this->mysqli === null) {
            $link = new mysqli($this->host, $this->username, $this->password, $this->databaseName, $this->port);
            if ($link->connect_errno !== 0) {
                throw new RuntimeException('MySQLi connection failed: ' . $link->connect_error);
            }
            $link->set_charset($this->charset);
            $this->mysqli = $link;
        }

        $stmt = $this->mysqli->prepare($sql);
        if ($stmt === false) {
            throw new RuntimeException('MySQLi prepare failed: ' . $this->mysqli->error);
        }

        if ($params !== []) {
            $types = '';
            $bindValues = [];
            foreach (array_values($params) as $val) {
                if (is_int($val) || is_bool($val)) {
                    $types .= 'i';
                    $bindValues[] = (int)$val;
                } elseif (is_float($val)) {
                    $types .= 'd';
                    $bindValues[] = $val;
                } else {
                    $types .= 's';
                    $bindValues[] = $val === null ? null : (string)$val;
                }
            }
            $stmt->bind_param($types, ...$bindValues);
        }

        return $stmt;
    }
}
