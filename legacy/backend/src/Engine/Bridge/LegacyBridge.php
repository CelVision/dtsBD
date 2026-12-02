<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Bridge;

use NMForce\PHPDTS\Engine\State\ActorState;
use NMForce\PHPDTS\Engine\State\RoomContext;

/**
 * Bidirectional zero-copy reference bridge between OO engine state and legacy globals/$pdata.
 */
class LegacyBridge
{
    /**
     * Bind a RoomContext's internal store by reference directly to `$GLOBALS`.
     */
    public static function bindRoomToGlobals(RoomContext $room): void
    {
        $room->bindToGlobals();
    }

    /**
     * Bind an ActorState by reference directly to a legacy `$pdata` array.
     *
     * Combined with `extract($pdata, EXTR_REFS)`, global variables (`$hp`, `$pls`, `$clbpara`, etc.)
     * and ActorState getters/setters mutate the exact same underlying values.
     */
    public static function bindActorToGlobals(ActorState $actor, array &$pdata): void
    {
        $actor->bindDataRef($pdata);
    }
}
