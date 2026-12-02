<?php

namespace NMForce\PHPDTS\Engine\Battle;

/**
 * Drop-in replacement for legacy `dbstuff` inside an active RoomInstance (M4.2).
 *
 * Serves hot-path SQL queries against `game`, `players`, `mapitem`, `maptrap`,
 * and `log` directly in RAM with zero MySQL round-trips, while delegating any
 * out-of-scope platform queries (`users`, `chat`, `shopitem`, `newsinfo`, etc.)
 * or complex unsupported SQL cleanly to `$realDb` when present.
 */
class InMemoryDbDriver
{
    /** @var RoomInstance */
    private $room;

    /** @var mixed */
    private $realDb;

    /** @var int */
    private $lastInsertId = 0;

    /** @var int */
    private $lastAffectedRows = 0;

    /** @var int */
    private $inMemoryQueryCount = 0;

    /** @var int */
    private $hotFallbackQueryCount = 0;

    /** @var int */
    private $platformQueryCount = 0;

    /** @var int */
    private $fallbackQueryCount = 0;

    /** @var string */
    private $lastError = '';

    /** @var int */
    private $lastErrno = 0;

    /**
     * @param RoomInstance $room
     * @param mixed        $realDb Optional real dbstuff connection for platform tables
     */
    public function __construct(RoomInstance $room, $realDb = null)
    {
        $this->room = $room;
        $this->realDb = $realDb;
    }

    public function getRoom(): RoomInstance
    {
        return $this->room;
    }

    public function getRealDb()
    {
        return $this->realDb;
    }

    public function getInMemoryQueryCount(): int
    {
        return $this->inMemoryQueryCount;
    }

    public function getHotFallbackQueryCount(): int
    {
        return $this->hotFallbackQueryCount;
    }

    public function getPlatformQueryCount(): int
    {
        return $this->platformQueryCount;
    }

    public function getFallbackQueryCount(): int
    {
        return $this->fallbackQueryCount;
    }

    public function resetMetrics(): void
    {
        $this->inMemoryQueryCount = 0;
        $this->hotFallbackQueryCount = 0;
        $this->platformQueryCount = 0;
        $this->fallbackQueryCount = 0;
    }

    public function connect($dbhost, $dbuser, $dbpw, $dbname = '', $pconnect = 0)
    {
        if ($this->realDb && method_exists($this->realDb, 'connect')) {
            return $this->realDb->connect($dbhost, $dbuser, $dbpw, $dbname, $pconnect);
        }
        return true;
    }

    public function select_db($dbname)
    {
        if ($this->realDb && method_exists($this->realDb, 'select_db')) {
            return $this->realDb->select_db($dbname);
        }
        return true;
    }

    public function query($sql, $type = '')
    {
        $sqlStr = trim((string)$sql);
        if ($sqlStr === '') {
            return false;
        }

        $handled = $this->tryExecuteInMemory($sqlStr);
        if ($handled['handled']) {
            $this->inMemoryQueryCount++;
            return $handled['result'];
        }

        if (!empty($handled['isHotTable']) || $this->mentionsHotTable($sqlStr)) {
            $this->hotFallbackQueryCount++;
        } else {
            $this->platformQueryCount++;
        }
        $this->fallbackQueryCount++;
        if ($this->realDb && is_object($this->realDb)) {
            $res = $this->realDb->query($sql, $type);
            if (method_exists($this->realDb, 'insert_id')) {
                $iid = (int)$this->realDb->insert_id();
                if ($iid > 0) {
                    $this->lastInsertId = $iid;
                }
            }
            if (method_exists($this->realDb, 'affected_rows')) {
                $this->lastAffectedRows = (int)$this->realDb->affected_rows();
            }
            return $res;
        }

        // Pure in-memory mode (no realDb): return empty result for SELECT, true otherwise
        if (preg_match('/^\s*SELECT\b/i', $sqlStr)) {
            return new InMemoryResult(array());
        }
        $this->lastAffectedRows = 0;
        return true;
    }

    public function queries($queries, $ignore_result = true)
    {
        if ($this->realDb && method_exists($this->realDb, 'queries')) {
            $this->fallbackQueryCount++;
            return $this->realDb->queries($queries, $ignore_result);
        }
        return true;
    }

    public function array_insert($dbname, $data, $on_duplicate_update = 0, $keycol = '')
    {
        $tableKey = $this->resolveTargetTable((string)$dbname);
        if ($tableKey === null) {
            $this->fallbackQueryCount++;
            if ($this->realDb && method_exists($this->realDb, 'array_insert')) {
                return $this->realDb->array_insert($dbname, $data, $on_duplicate_update, $keycol);
            }
            return '';
        }

        $this->inMemoryQueryCount++;
        if (!is_array($data) || empty($data)) {
            $this->lastAffectedRows = 0;
            return '';
        }

        $first = reset($data);
        $isMulti = is_array($first) && array_keys($data) === range(0, count($data) - 1);
        $rows = $isMulti ? $data : array($data);

        $affected = 0;
        foreach ($rows as $row) {
            if (!is_array($row) || empty($row)) {
                continue;
            }
            $cleanRow = $this->unescapeRowValues($row);
            $id = $this->insertRowIntoTable($tableKey, $cleanRow, (bool)$on_duplicate_update, (string)$keycol);
            if ($id > 0) {
                $this->lastInsertId = $id;
            }
            $affected++;
        }
        $this->lastAffectedRows = $affected;
        return '';
    }

    public function array_update($dbname, $data, $where, $o_data = null)
    {
        $tableKey = $this->resolveTargetTable((string)$dbname);
        if ($tableKey === null) {
            $this->fallbackQueryCount++;
            if ($this->realDb && method_exists($this->realDb, 'array_update')) {
                return $this->realDb->array_update($dbname, $data, $where, $o_data);
            }
            return '';
        }

        $this->inMemoryQueryCount++;
        if (!is_array($data) || empty($data)) {
            $this->lastAffectedRows = 0;
            return '';
        }

        $updates = array();
        foreach ($data as $key => $value) {
            if (!is_array($o_data) || !isset($o_data[$key]) || $value !== $o_data[$key]) {
                $updates[$key] = $this->unescapeValue($value);
            }
        }
        if (empty($updates)) {
            $this->lastAffectedRows = 0;
            return '';
        }

        $whereTokens = $this->tokenize((string)$where);
        $whereAst = !empty($whereTokens) ? $this->parseWhereTokens($whereTokens) : null;
        $affected = $this->applyUpdateToTable($tableKey, $updates, array(), $whereAst);
        $this->lastAffectedRows = $affected;
        return '';
    }

    public function multi_update($dbname, $data, $confield, $singleqry = '')
    {
        $tableKey = $this->resolveTargetTable((string)$dbname);
        if ($tableKey === null) {
            $this->fallbackQueryCount++;
            if ($this->realDb && method_exists($this->realDb, 'multi_update')) {
                return $this->realDb->multi_update($dbname, $data, $confield, $singleqry);
            }
            return '';
        }

        if ($singleqry !== '') {
            // Single-expression update mixes arbitrary SQL; handle per-row if simple or fallback
            if (strpos($singleqry, '=') !== false) {
                $this->fallbackQueryCount++;
                if ($this->realDb && method_exists($this->realDb, 'multi_update')) {
                    $this->room->flushDirtySnapshot($this->realDb);
                    $res = $this->realDb->multi_update($dbname, $data, $confield, $singleqry);
                    $this->room->reloadFromDb($this->realDb);
                    return $res;
                }
            }
        }

        $this->inMemoryQueryCount++;
        $affected = 0;
        if (is_array($data)) {
            foreach ($data as $rval) {
                if (!is_array($rval) || !isset($rval[$confield])) {
                    continue;
                }
                $condVal = $this->unescapeValue($rval[$confield]);
                $updates = array();
                foreach ($rval as $fk => $fv) {
                    if ($fk !== $confield) {
                        $updates[$fk] = $this->unescapeValue($fv);
                    }
                }
                $whereAst = array(
                    'type' => 'cmp',
                    'col' => (string)$confield,
                    'op' => '=',
                    'val' => $condVal,
                );
                $affected += $this->applyUpdateToTable($tableKey, $updates, array(), $whereAst);
            }
        }
        $this->lastAffectedRows = $affected;
        return '';
    }

    public function fetch_array($query, $result_type = MYSQLI_ASSOC)
    {
        if ($query instanceof InMemoryResult) {
            return $query->fetchArray((int)$result_type);
        }
        if ($this->realDb && method_exists($this->realDb, 'fetch_array') && $query) {
            return $this->realDb->fetch_array($query, $result_type);
        }
        return false;
    }

    public function fetch_row($query)
    {
        if ($query instanceof InMemoryResult) {
            return $query->fetchRow();
        }
        if ($this->realDb && method_exists($this->realDb, 'fetch_row') && $query) {
            return $this->realDb->fetch_row($query);
        }
        return false;
    }

    public function num_rows($query)
    {
        if ($query instanceof InMemoryResult) {
            return $query->numRows();
        }
        if ($this->realDb && method_exists($this->realDb, 'num_rows') && $query) {
            return $this->realDb->num_rows($query);
        }
        return 0;
    }

    public function num_fields($query)
    {
        if ($query instanceof InMemoryResult) {
            return $query->numFields();
        }
        if ($this->realDb && method_exists($this->realDb, 'num_fields') && $query) {
            return $this->realDb->num_fields($query);
        }
        return 0;
    }

    public function fetch_fields($query)
    {
        if ($query instanceof InMemoryResult) {
            return $query->fetchFields();
        }
        if ($this->realDb && method_exists($this->realDb, 'fetch_fields') && $query) {
            return $this->realDb->fetch_fields($query);
        }
        return array();
    }

    public function result($query, $row = 0, $field = 0)
    {
        if ($query instanceof InMemoryResult) {
            return $query->result((int)$row, $field);
        }
        if ($this->realDb && method_exists($this->realDb, 'result') && $query) {
            return $this->realDb->result($query, $row);
        }
        return null;
    }

    public function data_seek($query, $row = 0)
    {
        if ($query instanceof InMemoryResult) {
            return $query->dataSeek((int)$row);
        }
        if ($this->realDb && method_exists($this->realDb, 'data_seek') && $query) {
            return $this->realDb->data_seek($query, $row);
        }
        return false;
    }

    public function free_result($query)
    {
        if ($query instanceof InMemoryResult) {
            return true;
        }
        if ($this->realDb && method_exists($this->realDb, 'free_result') && $query) {
            return $this->realDb->free_result($query);
        }
        return true;
    }

    public function insert_id()
    {
        return $this->lastInsertId;
    }

    public function affected_rows()
    {
        return $this->lastAffectedRows;
    }

    public function error()
    {
        if ($this->lastError !== '') {
            return $this->lastError;
        }
        if ($this->realDb && method_exists($this->realDb, 'error')) {
            return $this->realDb->error();
        }
        return '';
    }

    public function errno()
    {
        if ($this->lastErrno !== 0) {
            return $this->lastErrno;
        }
        if ($this->realDb && method_exists($this->realDb, 'errno')) {
            return $this->realDb->errno();
        }
        return 0;
    }

    public function escape_string($str)
    {
        return addslashes((string)$str);
    }

    public function next_result()
    {
        if ($this->realDb && method_exists($this->realDb, 'next_result')) {
            return $this->realDb->next_result();
        }
        return false;
    }

    public function more_results()
    {
        if ($this->realDb && method_exists($this->realDb, 'more_results')) {
            return $this->realDb->more_results();
        }
        return false;
    }

    public function store_result()
    {
        if ($this->realDb && method_exists($this->realDb, 'store_result')) {
            return $this->realDb->store_result();
        }
        return false;
    }

    public function version()
    {
        if ($this->realDb && method_exists($this->realDb, 'version')) {
            return $this->realDb->version();
        }
        return '8.0.0-inmemory';
    }

    public function close()
    {
        return true;
    }

    public function halt($message = '', $sql = '')
    {
        throw new \RuntimeException('InMemoryDbDriver halt: ' . $message . ' SQL: ' . $sql);
    }

    // -------------------------------------------------------------------------
    // SQL Engine internals
    // -------------------------------------------------------------------------

    private function resolveTargetTable(string $rawTable): ?string
    {
        $clean = str_replace('`', '', trim($rawTable));
        if (strpos($clean, '.') !== false) {
            $parts = explode('.', $clean);
            $clean = end($parts);
        }
        $gtablepre = $this->room->getGlobalTablePrefix();
        $tablepre = $this->room->getTablePrefix();

        if ($clean === $gtablepre . 'game') {
            return 'game';
        }
        if ($clean === $tablepre . 'players') {
            return 'players';
        }
        if ($clean === $tablepre . 'mapitem') {
            return 'mapitem';
        }
        if ($clean === $tablepre . 'maptrap') {
            return 'maptrap';
        }
        if ($clean === $tablepre . 'log') {
            return 'log';
        }
        return null;
    }

    private function mentionsHotTable(string $sql): bool
    {
        $gtablepre = $this->room->getGlobalTablePrefix();
        $tablepre = $this->room->getTablePrefix();
        foreach (array(
            $gtablepre . 'game',
            $tablepre . 'players',
            $tablepre . 'mapitem',
            $tablepre . 'maptrap',
            $tablepre . 'log',
        ) as $tbl) {
            if ($tbl !== '' && stripos($sql, $tbl) !== false) {
                return true;
            }
        }
        return false;
    }

    private function tryExecuteInMemory(string $sql): array
    {
        $tokens = $this->tokenize($sql);
        if (empty($tokens)) {
            return array('handled' => false);
        }

        // Reject queries using JOIN, GROUP BY, HAVING, UNION, or nested SELECTs to safe fallback
        $selectCount = 0;
        foreach ($tokens as $tok) {
            if ($tok['type'] === 'word') {
                $kw = strtoupper($tok['value']);
                if ($kw === 'SELECT') {
                    $selectCount++;
                    if ($selectCount > 1) {
                        return array('handled' => false);
                    }
                } elseif (in_array($kw, array('JOIN', 'GROUP', 'HAVING', 'UNION', 'FOR'), true)) {
                    return array('handled' => false);
                }
            }
        }

        $firstKw = $tokens[0]['type'] === 'word' ? strtoupper($tokens[0]['value']) : '';
        try {
            if ($firstKw === 'SELECT') {
                return $this->execSelect($tokens);
            }
            if ($firstKw === 'INSERT') {
                return $this->execInsert($tokens);
            }
            if ($firstKw === 'UPDATE') {
                return $this->execUpdate($tokens);
            }
            if ($firstKw === 'DELETE') {
                return $this->execDelete($tokens);
            }
        } catch (\Throwable $e) {
            $this->lastError = $e->getMessage();
            return array('handled' => false, 'isHotTable' => true);
        }
        return array('handled' => false, 'isHotTable' => false);
    }

    private function execSelect(array $tokens): array
    {
        $n = count($tokens);
        $i = 1; // skip SELECT
        $distinct = false;
        if ($i < $n && $this->isWord($tokens[$i], 'DISTINCT')) {
            $distinct = true;
            $i++;
        }

        // Scan until top-level FROM
        $fromPos = -1;
        $depth = 0;
        for ($j = $i; $j < $n; $j++) {
            if ($tokens[$j]['value'] === '(') {
                $depth++;
            } elseif ($tokens[$j]['value'] === ')') {
                $depth--;
            } elseif ($depth === 0 && $this->isWord($tokens[$j], 'FROM')) {
                $fromPos = $j;
                break;
            }
        }
        if ($fromPos < 0 || $fromPos + 1 >= $n) {
            return array('handled' => false);
        }

        $selectTokens = array_slice($tokens, $i, $fromPos - $i);
        $i = $fromPos + 1;

        // Parse table name (and optional alias)
        $tableName = $this->readTableIdent($tokens, $i);
        $tableKey = $this->resolveTargetTable($tableName);
        if ($tableKey === null) {
            return array('handled' => false);
        }

        // Optional table alias before WHERE/ORDER/LIMIT
        if ($i < $n && $this->isWord($tokens[$i], 'AS')) {
            $i += 2;
        } elseif ($i < $n && $tokens[$i]['type'] === 'word'
            && !in_array(strtoupper($tokens[$i]['value']), array('WHERE', 'ORDER', 'LIMIT'), true)
        ) {
            $i++;
        }
        if ($i < $n && $tokens[$i]['value'] === ',') {
            return array('handled' => false); // multi-table comma join
        }

        // Split remaining clauses: WHERE, ORDER BY, LIMIT
        $whereTokens = array();
        $orderByTokens = array();
        $limitTokens = array();
        $section = '';
        $depth = 0;
        while ($i < $n) {
            $tok = $tokens[$i];
            if ($tok['value'] === ';') {
                break;
            }
            if ($depth === 0 && $tok['type'] === 'word') {
                $kw = strtoupper($tok['value']);
                if ($kw === 'WHERE') {
                    $section = 'WHERE';
                    $i++;
                    continue;
                }
                if ($kw === 'ORDER' && $i + 1 < $n && $this->isWord($tokens[$i + 1], 'BY')) {
                    $section = 'ORDER';
                    $i += 2;
                    continue;
                }
                if ($kw === 'LIMIT') {
                    $section = 'LIMIT';
                    $i++;
                    continue;
                }
            }
            if ($tok['value'] === '(') {
                $depth++;
            } elseif ($tok['value'] === ')') {
                $depth--;
            }
            if ($section === 'WHERE') {
                $whereTokens[] = $tok;
            } elseif ($section === 'ORDER') {
                $orderByTokens[] = $tok;
            } elseif ($section === 'LIMIT') {
                $limitTokens[] = $tok;
            } else {
                return array('handled' => false);
            }
            $i++;
        }

        $whereAst = !empty($whereTokens) ? $this->parseWhereTokens($whereTokens) : null;
        $rows = $this->getCandidateRows($tableKey, $whereAst);

        // Filter
        $matched = array();
        foreach ($rows as $row) {
            if ($whereAst === null || $this->evaluateAst($whereAst, $row)) {
                $matched[] = $row;
            }
        }

        // Order By
        if (!empty($orderByTokens)) {
            $this->applyOrderBy($matched, $orderByTokens);
        }

        // Projections & Aggregates
        $projections = $this->parseSelectProjections($selectTokens);
        if ($projections === null) {
            return array('handled' => false);
        }

        $hasAggregate = false;
        foreach ($projections as $proj) {
            if ($proj['kind'] === 'agg') {
                $hasAggregate = true;
                break;
            }
        }

        if ($hasAggregate) {
            $aggRow = array();
            foreach ($projections as $proj) {
                if ($proj['kind'] !== 'agg') {
                    $firstVal = !empty($matched) ? ($matched[0][$proj['col']] ?? null) : null;
                    $aggRow[$proj['alias']] = $firstVal;
                    continue;
                }
                $func = $proj['func'];
                $col = $proj['col'];
                $alias = $proj['alias'];
                if ($func === 'COUNT') {
                    if ($col === '*') {
                        $aggRow[$alias] = (string)count($matched);
                    } else {
                        $c = 0;
                        foreach ($matched as $mr) {
                            if (isset($mr[$col]) && $mr[$col] !== null) {
                                $c++;
                            }
                        }
                        $aggRow[$alias] = (string)$c;
                    }
                } elseif ($func === 'SUM') {
                    $s = 0;
                    foreach ($matched as $mr) {
                        $s += isset($mr[$col]) ? (float)$mr[$col] : 0;
                    }
                    $aggRow[$alias] = empty($matched) ? null : (string)$s;
                } elseif ($func === 'MAX') {
                    $max = null;
                    foreach ($matched as $mr) {
                        $v = $mr[$col] ?? null;
                        if ($v !== null && ($max === null || $this->compareScalar($v, $max) > 0)) {
                            $max = $v;
                        }
                    }
                    $aggRow[$alias] = $max !== null ? (string)$max : null;
                } elseif ($func === 'MIN') {
                    $min = null;
                    foreach ($matched as $mr) {
                        $v = $mr[$col] ?? null;
                        if ($v !== null && ($min === null || $this->compareScalar($v, $min) < 0)) {
                            $min = $v;
                        }
                    }
                    $aggRow[$alias] = $min !== null ? (string)$min : null;
                }
            }
            $projected = array($aggRow);
        } else {
            $projected = array();
            foreach ($matched as $mr) {
                $out = array();
                foreach ($projections as $proj) {
                    if ($proj['kind'] === 'star') {
                        foreach ($mr as $k => $v) {
                            $out[$k] = $v;
                        }
                    } else {
                        $col = $proj['col'];
                        $alias = $proj['alias'];
                        $out[$alias] = array_key_exists($col, $mr) ? $mr[$col] : null;
                    }
                }
                $projected[] = $out;
            }
            if ($distinct) {
                $seen = array();
                $deduped = array();
                foreach ($projected as $pr) {
                    $sig = serialize($pr);
                    if (!isset($seen[$sig])) {
                        $seen[$sig] = true;
                        $deduped[] = $pr;
                    }
                }
                $projected = $deduped;
            }
        }

        // Limit
        if (!empty($limitTokens)) {
            list($offset, $count) = $this->parseLimit($limitTokens);
            $projected = array_slice($projected, $offset, $count);
        }

        return array(
            'handled' => true,
            'result' => new InMemoryResult($projected),
        );
    }

    private function execInsert(array $tokens): array
    {
        $n = count($tokens);
        $i = 1;
        if ($i < $n && $this->isWord($tokens[$i], 'INTO')) {
            $i++;
        }
        $tableName = $this->readTableIdent($tokens, $i);
        $tableKey = $this->resolveTargetTable($tableName);
        if ($tableKey === null) {
            return array('handled' => false);
        }

        $cols = null;
        if ($i < $n && $tokens[$i]['value'] === '(') {
            $cols = array();
            $i++;
            while ($i < $n && $tokens[$i]['value'] !== ')') {
                if ($tokens[$i]['value'] !== ',') {
                    $col = $tokens[$i]['value'];
                    if (strpos($col, '.') !== false) {
                        $parts = explode('.', $col);
                        $col = end($parts);
                    }
                    $cols[] = $col;
                }
                $i++;
            }
            $i++; // skip ')'
        }

        if ($i >= $n || !$this->isWord($tokens[$i], 'VALUES')) {
            return array('handled' => false);
        }
        $i++;

        $onDuplicate = false;
        $tuples = array();
        while ($i < $n) {
            if ($tokens[$i]['value'] === ';') {
                break;
            }
            if ($this->isWord($tokens[$i], 'ON')) {
                $onDuplicate = true;
                break;
            }
            if ($tokens[$i]['value'] === ',') {
                $i++;
                continue;
            }
            if ($tokens[$i]['value'] === '(') {
                $i++;
                $vals = array();
                while ($i < $n && $tokens[$i]['value'] !== ')') {
                    if ($tokens[$i]['value'] === ',') {
                        $i++;
                        continue;
                    }
                    $vals[] = $this->readLiteralToken($tokens, $i);
                }
                $i++; // skip ')'
                $tuples[] = $vals;
                continue;
            }
            return array('handled' => false);
        }

        if (empty($tuples)) {
            return array('handled' => false);
        }

        $affected = 0;
        foreach ($tuples as $vals) {
            if ($cols === null) {
                return array('handled' => false);
            }
            if (count($cols) !== count($vals)) {
                return array('handled' => false);
            }
            $row = array();
            foreach ($cols as $idx => $col) {
                $row[$col] = $vals[$idx];
            }
            $id = $this->insertRowIntoTable($tableKey, $row, $onDuplicate, '');
            if ($id > 0) {
                $this->lastInsertId = $id;
            }
            $affected++;
        }
        $this->lastAffectedRows = $affected;
        return array('handled' => true, 'result' => true);
    }

    private function execUpdate(array $tokens): array
    {
        $n = count($tokens);
        $i = 1;
        $tableName = $this->readTableIdent($tokens, $i);
        $tableKey = $this->resolveTargetTable($tableName);
        if ($tableKey === null) {
            return array('handled' => false);
        }

        if ($i >= $n || !$this->isWord($tokens[$i], 'SET')) {
            return array('handled' => false);
        }
        $i++;

        $wherePos = -1;
        $depth = 0;
        for ($j = $i; $j < $n; $j++) {
            if ($tokens[$j]['value'] === '(') {
                $depth++;
            } elseif ($tokens[$j]['value'] === ')') {
                $depth--;
            } elseif ($depth === 0 && $this->isWord($tokens[$j], 'WHERE')) {
                $wherePos = $j;
                break;
            }
        }

        $setEnd = $wherePos >= 0 ? $wherePos : $n;
        if ($setEnd > 0 && $tokens[$setEnd - 1]['value'] === ';') {
            $setEnd--;
        }
        $setTokens = array_slice($tokens, $i, $setEnd - $i);
        $assignments = $this->parseSetClauses($setTokens);
        if ($assignments === null) {
            return array('handled' => false);
        }

        $whereAst = null;
        if ($wherePos >= 0) {
            $whereTokens = array_slice($tokens, $wherePos + 1);
            while (!empty($whereTokens) && end($whereTokens)['value'] === ';') {
                array_pop($whereTokens);
            }
            $whereAst = !empty($whereTokens) ? $this->parseWhereTokens($whereTokens) : null;
        }

        $affected = $this->applyUpdateToTable($tableKey, array(), $assignments, $whereAst);
        $this->lastAffectedRows = $affected;
        return array('handled' => true, 'result' => true);
    }

    private function execDelete(array $tokens): array
    {
        $n = count($tokens);
        $i = 1;
        if ($i < $n && $this->isWord($tokens[$i], 'FROM')) {
            $i++;
        }
        $tableName = $this->readTableIdent($tokens, $i);
        $tableKey = $this->resolveTargetTable($tableName);
        if ($tableKey === null) {
            return array('handled' => false);
        }

        $whereAst = null;
        if ($i < $n && $this->isWord($tokens[$i], 'WHERE')) {
            $whereTokens = array_slice($tokens, $i + 1);
            while (!empty($whereTokens) && end($whereTokens)['value'] === ';') {
                array_pop($whereTokens);
            }
            $whereAst = !empty($whereTokens) ? $this->parseWhereTokens($whereTokens) : null;
        }

        $affected = $this->applyDeleteToTable($tableKey, $whereAst);
        $this->lastAffectedRows = $affected;
        return array('handled' => true, 'result' => true);
    }

    private function getTableRows(string $tableKey): array
    {
        switch ($tableKey) {
            case 'game':
                $g = $this->room->getGameRow();
                return !empty($g) ? array($g) : array();
            case 'players':
                return array_values($this->room->getAllPlayers());
            case 'mapitem':
                return array_values($this->room->getAllMapItems());
            case 'maptrap':
                return array_values($this->room->getAllMapTraps());
            case 'log':
                return array_values($this->room->getLogs());
        }
        return array();
    }

    /**
     * Select candidate rows using RoomInstance primary-key or secondary `pls` bucket indexes
     * whenever top-level AND conjunctions supply an indexable equality or IN predicate.
     *
     * @return array<int, array<string, mixed>>
     */
    private function getCandidateRows(string $tableKey, ?array $whereAst): array
    {
        if ($whereAst === null || !in_array($tableKey, array('players', 'mapitem', 'maptrap'), true)) {
            return $this->getTableRows($tableKey);
        }

        $eq = array();
        $in = array();
        $this->collectAndIndexConstraints($whereAst, $eq, $in);

        $pkCol = $tableKey === 'players' ? 'pid' : ($tableKey === 'mapitem' ? 'iid' : 'tid');
        if (array_key_exists($pkCol, $eq) && $this->isIntLiteral($eq[$pkCol])) {
            $pkId = (int)$eq[$pkCol];
            if ($tableKey === 'players') {
                $row = $this->room->getPlayerByPid($pkId);
            } elseif ($tableKey === 'mapitem') {
                $row = $this->room->getMapItemByIid($pkId);
            } else {
                $row = $this->room->getMapTrapByTid($pkId);
            }
            return $row !== null ? array($row) : array();
        }

        if (array_key_exists('pls', $eq) && $this->isIntLiteral($eq['pls'])) {
            $pls = (int)$eq['pls'];
            if ($tableKey === 'players') {
                return $this->room->getPlayersByPls($pls);
            }
            if ($tableKey === 'mapitem') {
                return $this->room->getMapItemsByPls($pls);
            }
            return $this->room->getMapTrapsByPls($pls);
        }

        if (isset($in['pls']) && is_array($in['pls']) && !empty($in['pls'])) {
            $seenPls = array();
            $out = array();
            foreach ($in['pls'] as $candPls) {
                if (!$this->isIntLiteral($candPls)) {
                    return $this->getTableRows($tableKey);
                }
                $plsInt = (int)$candPls;
                if (isset($seenPls[$plsInt])) {
                    continue;
                }
                $seenPls[$plsInt] = true;
                $bucket = $tableKey === 'players'
                    ? $this->room->getPlayersByPls($plsInt)
                    : ($tableKey === 'mapitem' ? $this->room->getMapItemsByPls($plsInt) : $this->room->getMapTrapsByPls($plsInt));
                foreach ($bucket as $r) {
                    $out[] = $r;
                }
            }
            return $out;
        }

        return $this->getTableRows($tableKey);
    }

    private function collectAndIndexConstraints(array $ast, array &$eq, array &$in): void
    {
        $type = isset($ast['type']) ? $ast['type'] : '';
        if ($type === 'and') {
            $this->collectAndIndexConstraints($ast['left'], $eq, $in);
            $this->collectAndIndexConstraints($ast['right'], $eq, $in);
            return;
        }
        if ($type === 'cmp' && isset($ast['op']) && $ast['op'] === '=') {
            $col = strtolower((string)$ast['col']);
            if (!array_key_exists($col, $eq)) {
                $eq[$col] = $ast['val'];
            }
            return;
        }
        if ($type === 'in' && empty($ast['neg']) && isset($ast['list']) && is_array($ast['list'])) {
            $col = strtolower((string)$ast['col']);
            if (!array_key_exists($col, $in)) {
                $in[$col] = $ast['list'];
            }
        }
    }

    /**
     * @param mixed $val
     */
    private function isIntLiteral($val): bool
    {
        if (is_int($val)) {
            return true;
        }
        if (!is_string($val)) {
            return false;
        }
        return preg_match('/^\s*-?\d+\s*$/', $val) === 1;
    }

    private function insertRowIntoTable(string $tableKey, array $row, bool $onDuplicate, string $keyCol): int
    {
        switch ($tableKey) {
            case 'game':
                $row['groomid'] = $this->room->getRoomId();
                $this->room->updateGameRow($row);
                return $this->room->getRoomId();
            case 'players':
                return $this->room->upsertPlayer($row);
            case 'mapitem':
                return $this->room->insertMapItem($row);
            case 'maptrap':
                return $this->room->insertMapTrap($row);
            case 'log':
                return $this->room->insertLog($row);
        }
        return 0;
    }

    private function applyUpdateToTable(string $tableKey, array $literalUpdates, array $exprUpdates, ?array $whereAst): int
    {
        $rows = $this->getCandidateRows($tableKey, $whereAst);
        $count = 0;
        foreach ($rows as $row) {
            if ($whereAst !== null && !$this->evaluateAst($whereAst, $row)) {
                continue;
            }
            $newRow = $row;
            foreach ($literalUpdates as $k => $v) {
                $newRow[$k] = $v;
            }
            foreach ($exprUpdates as $assign) {
                $col = $assign['col'];
                if ($assign['kind'] === 'literal') {
                    $newRow[$col] = $assign['val'];
                } elseif ($assign['kind'] === 'arith') {
                    $baseCol = $assign['baseCol'];
                    $baseVal = isset($newRow[$baseCol]) ? (float)$newRow[$baseCol] : 0;
                    $delta = (float)$assign['delta'];
                    $res = $assign['op'] === '+' ? ($baseVal + $delta) : ($baseVal - $delta);
                    $newRow[$col] = (int)$res == $res ? (int)$res : $res;
                } elseif ($assign['kind'] === 'col') {
                    $srcCol = $assign['srcCol'];
                    $newRow[$col] = array_key_exists($srcCol, $newRow) ? $newRow[$srcCol] : '';
                }
            }
            switch ($tableKey) {
                case 'game':
                    $this->room->updateGameRow($newRow);
                    break;
                case 'players':
                    $this->room->upsertPlayer($newRow);
                    break;
                case 'mapitem':
                    $this->room->upsertMapItem($newRow);
                    break;
                case 'maptrap':
                    $this->room->upsertMapTrap($newRow);
                    break;
                case 'log':
                    $this->room->upsertLog($newRow);
                    break;
            }
            $count++;
        }
        return $count;
    }

    private function applyDeleteToTable(string $tableKey, ?array $whereAst): int
    {
        $rows = $this->getCandidateRows($tableKey, $whereAst);
        $count = 0;
        foreach ($rows as $row) {
            if ($whereAst !== null && !$this->evaluateAst($whereAst, $row)) {
                continue;
            }
            switch ($tableKey) {
                case 'players':
                    if (isset($row['pid']) && $this->room->deletePlayerByPid((int)$row['pid'])) {
                        $count++;
                    }
                    break;
                case 'mapitem':
                    if (isset($row['iid']) && $this->room->deleteMapItemByIid((int)$row['iid'])) {
                        $count++;
                    }
                    break;
                case 'maptrap':
                    if (isset($row['tid']) && $this->room->deleteMapTrapByTid((int)$row['tid'])) {
                        $count++;
                    }
                    break;
                case 'log':
                    if (isset($row['lid']) && $this->room->deleteLogByLid((int)$row['lid'])) {
                        $count++;
                    }
                    break;
            }
        }
        return $count;
    }

    // -------------------------------------------------------------------------
    // SQL Tokenizer & Parser helpers
    // -------------------------------------------------------------------------

    private function tokenize(string $sql): array
    {
        $tokens = array();
        $len = strlen($sql);
        $i = 0;
        while ($i < $len) {
            $ch = $sql[$i];
            if ($ch === ' ' || $ch === "\t" || $ch === "\n" || $ch === "\r") {
                $i++;
                continue;
            }
            if ($ch === "'" || $ch === '"') {
                $quote = $ch;
                $i++;
                $buf = '';
                while ($i < $len) {
                    $c = $sql[$i];
                    if ($c === '\\' && $i + 1 < $len) {
                        $next = $sql[$i + 1];
                        if ($next === 'n') {
                            $buf .= "\n";
                        } elseif ($next === 'r') {
                            $buf .= "\r";
                        } elseif ($next === 't') {
                            $buf .= "\t";
                        } elseif ($next === '0') {
                            $buf .= "\0";
                        } else {
                            $buf .= $next;
                        }
                        $i += 2;
                        continue;
                    }
                    if ($c === $quote) {
                        if ($i + 1 < $len && $sql[$i + 1] === $quote) {
                            $buf .= $quote;
                            $i += 2;
                            continue;
                        }
                        $i++;
                        break;
                    }
                    $buf .= $c;
                    $i++;
                }
                $tokens[] = array('type' => 'string', 'value' => $buf);
                continue;
            }
            if ($ch === '`') {
                $i++;
                $buf = '';
                while ($i < $len && $sql[$i] !== '`') {
                    $buf .= $sql[$i];
                    $i++;
                }
                if ($i < $len) {
                    $i++;
                }
                $tokens[] = array('type' => 'word', 'value' => $buf, 'quoted' => true);
                continue;
            }
            if ($i + 1 < $len) {
                $two = $ch . $sql[$i + 1];
                if (in_array($two, array('!=', '<>', '<=', '>=', '&&', '||'), true)) {
                    $tokens[] = array('type' => 'op', 'value' => $two);
                    $i += 2;
                    continue;
                }
            }
            if (in_array($ch, array('(', ')', ',', ';', '.', '=', '<', '>', '+', '-', '*', '/'), true)) {
                $tokens[] = array('type' => 'punct', 'value' => $ch);
                $i++;
                continue;
            }
            if (ctype_digit($ch)) {
                $buf = '';
                while ($i < $len && (ctype_digit($sql[$i]) || $sql[$i] === '.')) {
                    $buf .= $sql[$i];
                    $i++;
                }
                $tokens[] = array('type' => 'number', 'value' => $buf);
                continue;
            }
            if (ctype_alpha($ch) || $ch === '_' || ord($ch) > 127) {
                $buf = '';
                while ($i < $len && (ctype_alnum($sql[$i]) || $sql[$i] === '_' || ord($sql[$i]) > 127)) {
                    $buf .= $sql[$i];
                    $i++;
                }
                $tokens[] = array('type' => 'word', 'value' => $buf, 'quoted' => false);
                continue;
            }
            $i++;
        }
        return $tokens;
    }

    private function isWord(array $tok, string $word): bool
    {
        return $tok['type'] === 'word' && empty($tok['quoted']) && strtoupper($tok['value']) === $word;
    }

    private function readTableIdent(array $tokens, int &$i): string
    {
        if ($i >= count($tokens)) {
            return '';
        }
        $name = $tokens[$i]['value'];
        $i++;
        if ($i + 1 < count($tokens) && $tokens[$i]['value'] === '.') {
            $name .= '.' . $tokens[$i + 1]['value'];
            $i += 2;
        }
        return $name;
    }

    private function readLiteralToken(array $tokens, int &$i)
    {
        $sign = 1;
        if ($i < count($tokens) && $tokens[$i]['value'] === '-') {
            $sign = -1;
            $i++;
        } elseif ($i < count($tokens) && $tokens[$i]['value'] === '+') {
            $i++;
        }
        if ($i >= count($tokens)) {
            return '';
        }
        $tok = $tokens[$i];
        $i++;
        if ($tok['type'] === 'string') {
            return $tok['value'];
        }
        if ($tok['type'] === 'number') {
            $num = strpos($tok['value'], '.') !== false ? (float)$tok['value'] : (int)$tok['value'];
            return $sign * $num;
        }
        if ($tok['type'] === 'word' && empty($tok['quoted']) && strtoupper($tok['value']) === 'NULL') {
            return null;
        }
        return $tok['value'];
    }

    private function parseSelectProjections(array $tokens): ?array
    {
        if (empty($tokens)) {
            return null;
        }
        // Split by top-level commas
        $groups = array();
        $cur = array();
        $depth = 0;
        foreach ($tokens as $tok) {
            if ($tok['value'] === '(') {
                $depth++;
            } elseif ($tok['value'] === ')') {
                $depth--;
            } elseif ($depth === 0 && $tok['value'] === ',') {
                $groups[] = $cur;
                $cur = array();
                continue;
            }
            $cur[] = $tok;
        }
        if (!empty($cur)) {
            $groups[] = $cur;
        }

        $projections = array();
        foreach ($groups as $g) {
            $gn = count($g);
            if ($gn === 1 && $g[0]['value'] === '*') {
                $projections[] = array('kind' => 'star');
                continue;
            }
            // Strip table.* if present
            if ($gn === 3 && $g[1]['value'] === '.' && $g[2]['value'] === '*') {
                $projections[] = array('kind' => 'star');
                continue;
            }
            // Check COUNT(*), COUNT(col), MAX(col), MIN(col), SUM(col)
            if ($gn >= 4 && $g[0]['type'] === 'word' && $g[1]['value'] === '(') {
                $fn = strtoupper($g[0]['value']);
                if (in_array($fn, array('COUNT', 'MAX', 'MIN', 'SUM'), true)) {
                    $closeIdx = -1;
                    for ($k = 2; $k < $gn; $k++) {
                        if ($g[$k]['value'] === ')') {
                            $closeIdx = $k;
                            break;
                        }
                    }
                    if ($closeIdx >= 2) {
                        $arg = $g[2]['value'];
                        if ($closeIdx === 4 && $g[3]['value'] === '*') {
                            $arg = '*';
                        } elseif ($closeIdx === 5 && $g[3]['value'] === '.') {
                            $arg = $g[4]['value'];
                        }
                        $alias = strtolower($fn) . '(' . $arg . ')';
                        if ($closeIdx + 1 < $gn) {
                            if ($this->isWord($g[$closeIdx + 1], 'AS') && $closeIdx + 2 < $gn) {
                                $alias = $g[$closeIdx + 2]['value'];
                            } else {
                                $alias = $g[$closeIdx + 1]['value'];
                            }
                        }
                        $projections[] = array('kind' => 'agg', 'func' => $fn, 'col' => $arg, 'alias' => $alias);
                        continue;
                    }
                }
            }
            // Regular column [table.]col [AS alias]
            $colIdx = 0;
            if ($gn >= 3 && $g[1]['value'] === '.') {
                $colName = $g[2]['value'];
                $colIdx = 3;
            } else {
                $colName = $g[0]['value'];
                $colIdx = 1;
            }
            $alias = $colName;
            if ($colIdx < $gn) {
                if ($this->isWord($g[$colIdx], 'AS') && $colIdx + 1 < $gn) {
                    $alias = $g[$colIdx + 1]['value'];
                } elseif ($g[$colIdx]['type'] === 'word') {
                    $alias = $g[$colIdx]['value'];
                } else {
                    return null;
                }
            }
            $projections[] = array('kind' => 'col', 'col' => $colName, 'alias' => $alias);
        }
        return $projections;
    }

    private function parseSetClauses(array $tokens): ?array
    {
        if (empty($tokens)) {
            return null;
        }
        $assignments = array();
        $n = count($tokens);
        $i = 0;
        while ($i < $n) {
            if ($tokens[$i]['value'] === ',') {
                $i++;
                continue;
            }
            $col = $tokens[$i]['value'];
            $i++;
            if ($i + 1 < $n && $tokens[$i]['value'] === '.') {
                $col = $tokens[$i + 1]['value'];
                $i += 2;
            }
            if ($i >= $n || $tokens[$i]['value'] !== '=') {
                return null;
            }
            $i++;
            if ($i >= $n) {
                return null;
            }

            // Look ahead for arith expression: col + delta or col - delta
            if ($tokens[$i]['type'] === 'word'
                && ($i + 2 < $n)
                && ($tokens[$i + 1]['value'] === '+' || $tokens[$i + 1]['value'] === '-')
            ) {
                $baseCol = $tokens[$i]['value'];
                $op = $tokens[$i + 1]['value'];
                $i += 2;
                $delta = $this->readLiteralToken($tokens, $i);
                $assignments[] = array('kind' => 'arith', 'col' => $col, 'baseCol' => $baseCol, 'op' => $op, 'delta' => $delta);
                continue;
            }

            // Look ahead for literal vs column reference
            if ($tokens[$i]['type'] === 'string' || $tokens[$i]['type'] === 'number'
                || $tokens[$i]['value'] === '-' || $tokens[$i]['value'] === '+'
                || ($tokens[$i]['type'] === 'word' && empty($tokens[$i]['quoted']) && strtoupper($tokens[$i]['value']) === 'NULL')
            ) {
                $val = $this->readLiteralToken($tokens, $i);
                $assignments[] = array('kind' => 'literal', 'col' => $col, 'val' => $val);
            } else {
                $srcCol = $tokens[$i]['value'];
                $i++;
                $assignments[] = array('kind' => 'col', 'col' => $col, 'srcCol' => $srcCol);
            }
        }
        return $assignments;
    }

    private function parseWhereTokens(array $tokens): array
    {
        $pos = 0;
        return $this->parseOrExpr($tokens, $pos);
    }

    private function parseOrExpr(array $tokens, int &$pos): array
    {
        $left = $this->parseAndExpr($tokens, $pos);
        while ($pos < count($tokens)) {
            $t = $tokens[$pos];
            if ($this->isWord($t, 'OR') || $t['value'] === '||') {
                $pos++;
                $right = $this->parseAndExpr($tokens, $pos);
                $left = array('type' => 'or', 'left' => $left, 'right' => $right);
            } else {
                break;
            }
        }
        return $left;
    }

    private function parseAndExpr(array $tokens, int &$pos): array
    {
        $left = $this->parsePrimaryExpr($tokens, $pos);
        while ($pos < count($tokens)) {
            $t = $tokens[$pos];
            if ($this->isWord($t, 'AND') || $t['value'] === '&&') {
                $pos++;
                $right = $this->parsePrimaryExpr($tokens, $pos);
                $left = array('type' => 'and', 'left' => $left, 'right' => $right);
            } else {
                break;
            }
        }
        return $left;
    }

    private function parsePrimaryExpr(array $tokens, int &$pos): array
    {
        $n = count($tokens);
        if ($pos >= $n) {
            return array('type' => 'bool', 'val' => true);
        }
        if ($tokens[$pos]['value'] === '(') {
            $pos++;
            $inner = $this->parseOrExpr($tokens, $pos);
            if ($pos < $n && $tokens[$pos]['value'] === ')') {
                $pos++;
            }
            return $inner;
        }
        if ($this->isWord($tokens[$pos], 'NOT')) {
            $pos++;
            return array('type' => 'not', 'expr' => $this->parsePrimaryExpr($tokens, $pos));
        }

        // Column name [table.]col
        $col = $tokens[$pos]['value'];
        $pos++;
        if ($pos + 1 < $n && $tokens[$pos]['value'] === '.') {
            $col = $tokens[$pos + 1]['value'];
            $pos += 2;
        }
        if ($pos >= $n) {
            return array('type' => 'bool', 'val' => true);
        }

        // IS [NOT] NULL
        if ($this->isWord($tokens[$pos], 'IS')) {
            $pos++;
            $neg = false;
            if ($pos < $n && $this->isWord($tokens[$pos], 'NOT')) {
                $neg = true;
                $pos++;
            }
            if ($pos < $n && $this->isWord($tokens[$pos], 'NULL')) {
                $pos++;
            }
            return array('type' => 'isnull', 'col' => $col, 'neg' => $neg);
        }

        // [NOT] IN (...) / [NOT] LIKE 'pat'
        $neg = false;
        if ($this->isWord($tokens[$pos], 'NOT')) {
            $neg = true;
            $pos++;
        }
        if ($pos < $n && $this->isWord($tokens[$pos], 'IN')) {
            $pos++;
            $list = array();
            if ($pos < $n && $tokens[$pos]['value'] === '(') {
                $pos++;
                while ($pos < $n && $tokens[$pos]['value'] !== ')') {
                    if ($tokens[$pos]['value'] === ',') {
                        $pos++;
                        continue;
                    }
                    $list[] = $this->readLiteralToken($tokens, $pos);
                }
                if ($pos < $n && $tokens[$pos]['value'] === ')') {
                    $pos++;
                }
            }
            return array('type' => 'in', 'col' => $col, 'list' => $list, 'neg' => $neg);
        }
        if ($pos < $n && $this->isWord($tokens[$pos], 'LIKE')) {
            $pos++;
            $pat = (string)$this->readLiteralToken($tokens, $pos);
            return array('type' => 'like', 'col' => $col, 'pattern' => $pat, 'neg' => $neg);
        }

        // Binary comparison operator
        $op = $tokens[$pos]['value'];
        $pos++;
        if ($pos < $n && $tokens[$pos]['type'] === 'word' && empty($tokens[$pos]['quoted'])
            && strtoupper($tokens[$pos]['value']) !== 'NULL'
            && strtoupper($tokens[$pos]['value']) !== 'AND'
            && strtoupper($tokens[$pos]['value']) !== 'OR'
        ) {
            // Could be unquoted column name on RHS, treat as colref
            $rhsCol = $tokens[$pos]['value'];
            $pos++;
            return array('type' => 'cmp_col', 'col' => $col, 'op' => $op, 'rhsCol' => $rhsCol);
        }
        $val = $this->readLiteralToken($tokens, $pos);
        return array('type' => 'cmp', 'col' => $col, 'op' => $op, 'val' => $val);
    }

    private function evaluateAst(array $ast, array $row): bool
    {
        switch ($ast['type']) {
            case 'bool':
                return (bool)$ast['val'];
            case 'not':
                return !$this->evaluateAst($ast['expr'], $row);
            case 'and':
                return $this->evaluateAst($ast['left'], $row) && $this->evaluateAst($ast['right'], $row);
            case 'or':
                return $this->evaluateAst($ast['left'], $row) || $this->evaluateAst($ast['right'], $row);
            case 'isnull':
                $isNull = !array_key_exists($ast['col'], $row) || $row[$ast['col']] === null;
                return $ast['neg'] ? !$isNull : $isNull;
            case 'in':
                $val = $row[$ast['col']] ?? null;
                $found = false;
                foreach ($ast['list'] as $cand) {
                    if ($this->compareScalar($val, $cand) === 0) {
                        $found = true;
                        break;
                    }
                }
                return $ast['neg'] ? !$found : $found;
            case 'like':
                $val = (string)($row[$ast['col']] ?? '');
                $regex = '/^' . str_replace(array('%', '_'), array('.*', '.'), preg_quote($ast['pattern'], '/')) . '$/iu';
                $matched = preg_match($regex, $val) === 1;
                return $ast['neg'] ? !$matched : $matched;
            case 'cmp_col':
                $left = $row[$ast['col']] ?? null;
                $right = $row[$ast['rhsCol']] ?? null;
                return $this->evalComparison($left, $ast['op'], $right);
            case 'cmp':
                $left = $row[$ast['col']] ?? null;
                return $this->evalComparison($left, $ast['op'], $ast['val']);
        }
        return false;
    }

    private function evalComparison($left, string $op, $right): bool
    {
        $cmp = $this->compareScalar($left, $right);
        switch ($op) {
            case '=':
                return $cmp === 0;
            case '!=':
            case '<>':
                return $cmp !== 0;
            case '<':
                return $cmp < 0;
            case '<=':
                return $cmp <= 0;
            case '>':
                return $cmp > 0;
            case '>=':
                return $cmp >= 0;
        }
        return false;
    }

    private function compareScalar($left, $right): int
    {
        if ($left === null && $right === null) {
            return 0;
        }
        if ($left === null) {
            return -1;
        }
        if ($right === null) {
            return 1;
        }
        if (is_numeric($left) && is_numeric($right)) {
            $fl = (float)$left;
            $fr = (float)$right;
            if ($fl < $fr) {
                return -1;
            }
            if ($fl > $fr) {
                return 1;
            }
            return 0;
        }
        return strcmp((string)$left, (string)$right);
    }

    private function applyOrderBy(array &$rows, array $tokens): void
    {
        if (count($rows) <= 1) {
            return;
        }
        // Check RAND()
        if ($this->isWord($tokens[0], 'RAND')) {
            shuffle($rows);
            return;
        }
        $specs = array();
        $n = count($tokens);
        $i = 0;
        while ($i < $n) {
            if ($tokens[$i]['value'] === ',') {
                $i++;
                continue;
            }
            $col = $tokens[$i]['value'];
            $i++;
            if ($i + 1 < $n && $tokens[$i]['value'] === '.') {
                $col = $tokens[$i + 1]['value'];
                $i += 2;
            }
            $dir = 'ASC';
            if ($i < $n && ($this->isWord($tokens[$i], 'DESC') || $this->isWord($tokens[$i], 'ASC'))) {
                $dir = strtoupper($tokens[$i]['value']);
                $i++;
            }
            $specs[] = array('col' => $col, 'dir' => $dir);
        }
        if (empty($specs)) {
            return;
        }
        usort($rows, function ($a, $b) use ($specs) {
            foreach ($specs as $sp) {
                $va = $a[$sp['col']] ?? '';
                $vb = $b[$sp['col']] ?? '';
                $cmp = $this->compareScalar($va, $vb);
                if ($cmp !== 0) {
                    return $sp['dir'] === 'DESC' ? -$cmp : $cmp;
                }
            }
            return 0;
        });
    }

    private function parseLimit(array $tokens): array
    {
        $nums = array();
        foreach ($tokens as $tok) {
            if ($tok['type'] === 'number') {
                $nums[] = (int)$tok['value'];
            }
        }
        if (count($nums) >= 2) {
            return array(max(0, $nums[0]), max(0, $nums[1]));
        }
        if (count($nums) === 1) {
            return array(0, max(0, $nums[0]));
        }
        return array(0, PHP_INT_MAX);
    }

    private function unescapeRowValues(array $row): array
    {
        $out = array();
        foreach ($row as $k => $v) {
            $out[$k] = $this->unescapeValue($v);
        }
        return $out;
    }

    private function unescapeValue($v)
    {
        if (!is_string($v)) {
            return $v;
        }
        if (strpos($v, '\\') === false) {
            return $v;
        }
        $len = strlen($v);
        $out = '';
        for ($i = 0; $i < $len; $i++) {
            if ($v[$i] === '\\' && $i + 1 < $len) {
                $next = $v[$i + 1];
                if ($next === 'n') {
                    $out .= "\n";
                } elseif ($next === 'r') {
                    $out .= "\r";
                } elseif ($next === 't') {
                    $out .= "\t";
                } elseif ($next === '0') {
                    $out .= "\0";
                } else {
                    $out .= $next;
                }
                $i++;
                continue;
            }
            $out .= $v[$i];
        }
        return $out;
    }
}

/**
 * Cursor-backed result object returned by InMemoryDbDriver::query().
 */
class InMemoryResult
{
    /** @var array<int, array> */
    private $rows;

    /** @var int */
    private $cursor = 0;

    /** @var int */
    private $count;

    public function __construct(array $rows)
    {
        $this->rows = array_values($rows);
        $this->count = count($this->rows);
    }

    public function fetchArray(int $resultType = MYSQLI_ASSOC)
    {
        if ($this->cursor >= $this->count) {
            return false;
        }
        $row = $this->rows[$this->cursor++];
        if ($resultType === MYSQLI_NUM) {
            return array_values($row);
        }
        if ($resultType === MYSQLI_BOTH) {
            return array_merge($row, array_values($row));
        }
        return $row;
    }

    public function fetchRow()
    {
        return $this->fetchArray(MYSQLI_NUM);
    }

    public function numRows(): int
    {
        return $this->count;
    }

    public function numFields(): int
    {
        if ($this->count === 0) {
            return 0;
        }
        return count($this->rows[0]);
    }

    public function fetchFields(): array
    {
        if ($this->count === 0) {
            return array();
        }
        $fields = array();
        foreach (array_keys($this->rows[0]) as $name) {
            $obj = new \stdClass();
            $obj->name = $name;
            $fields[] = $obj;
        }
        return $fields;
    }

    public function result(int $row = 0, $field = 0)
    {
        if ($row < 0 || $row >= $this->count) {
            return null;
        }
        $target = $this->rows[$row];
        if (is_int($field)) {
            $vals = array_values($target);
            return isset($vals[$field]) ? $vals[$field] : null;
        }
        return array_key_exists($field, $target) ? $target[$field] : null;
    }

    public function dataSeek(int $row): bool
    {
        if ($row < 0 || ($this->count > 0 && $row >= $this->count)) {
            return false;
        }
        $this->cursor = $row;
        return true;
    }
}
