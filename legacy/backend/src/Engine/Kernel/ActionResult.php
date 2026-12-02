<?php

declare(strict_types=1);

namespace NMForce\PHPDTS\Engine\Kernel;

use NMForce\PHPDTS\Engine\Event\DomainEvent;

/**
 * Protocol-neutral result model separating engine events and state deltas from presentation HTML.
 */
class ActionResult
{
    /** @var DomainEvent[] */
    private array $events = [];

    /** @var array<string, mixed> */
    private array $stateDelta = [];

    /** @var array<string, string> */
    private array $innerHtml = [];

    /** @var array<string, mixed> */
    private array $values = [];

    /** @var array<string, string> */
    private array $display = [];

    private string $logHtml = '';
    private string $cmdHtml = '';
    private string $mainTemplate = 'profile';
    private string $mainHtml = '';
    private string $mode = 'command';
    private ?string $redirectUrl = null;
    private ?string $openDialog = null;
    private ?string $dialogueId = null;
    private ?int $timerMs = null;
    private ?int $bgPls = null;
    private string $plsLabel = '';
    private int $aliveNum = 0;
    private string $noticeHtml = '';
    private ?string $errorHtml = null;
    private ?string $bgmHtml = null;
    private string $teamId = '';
    private string $chatTypeHtml = '';

    /**
     * @param DomainEvent[] $events
     */
    public function setEvents(array $events): void
    {
        $this->events = $events;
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

    /**
     * @param array<string, mixed> $stateDelta
     */
    public function setStateDelta(array $stateDelta): void
    {
        $this->stateDelta = $stateDelta;
    }

    /**
     * @return array<string, mixed>
     */
    public function getStateDelta(): array
    {
        return $this->stateDelta;
    }

    public function setInnerHtml(string $id, string $html): void
    {
        $this->innerHtml[$id] = $html;
    }

    /**
     * @return array<string, string>
     */
    public function getInnerHtml(): array
    {
        return $this->innerHtml;
    }

    public function setValue(string $id, $val): void
    {
        $this->values[$id] = $val;
    }

    /**
     * @return array<string, mixed>
     */
    public function getValues(): array
    {
        return $this->values;
    }

    public function setDisplay(string $id, string $styleDisplay): void
    {
        $this->display[$id] = $styleDisplay;
    }

    /**
     * @return array<string, string>
     */
    public function getDisplay(): array
    {
        return $this->display;
    }

    public function getLogHtml(): string
    {
        return $this->logHtml;
    }

    public function setLogHtml(string $logHtml): void
    {
        $this->logHtml = $logHtml;
        $this->innerHtml['log'] = $logHtml;
    }

    public function getCmdHtml(): string
    {
        return $this->cmdHtml;
    }

    public function setCmdHtml(string $cmdHtml): void
    {
        $this->cmdHtml = $cmdHtml;
        $this->innerHtml['cmd'] = $cmdHtml;
    }

    public function getMainTemplate(): string
    {
        return $this->mainTemplate;
    }

    public function setMainTemplate(string $mainTemplate): void
    {
        $this->mainTemplate = $mainTemplate !== '' ? $mainTemplate : 'profile';
    }

    public function getMainHtml(): string
    {
        return $this->mainHtml;
    }

    public function setMainHtml(string $mainHtml): void
    {
        $this->mainHtml = $mainHtml;
        $this->innerHtml['main'] = $mainHtml;
    }

    public function getMode(): string
    {
        return $this->mode;
    }

    public function setMode(string $mode): void
    {
        $this->mode = $mode;
    }

    public function getRedirectUrl(): ?string
    {
        return $this->redirectUrl;
    }

    public function setRedirectUrl(?string $redirectUrl): void
    {
        $this->redirectUrl = $redirectUrl;
    }

    public function getOpenDialog(): ?string
    {
        return $this->openDialog;
    }

    public function setOpenDialog(?string $openDialog): void
    {
        $this->openDialog = $openDialog;
    }

    public function getDialogueId(): ?string
    {
        return $this->dialogueId;
    }

    public function setDialogueId(?string $dialogueId): void
    {
        $this->dialogueId = $dialogueId;
    }

    public function getTimerMs(): ?int
    {
        return $this->timerMs;
    }

    public function setTimerMs(?int $timerMs): void
    {
        $this->timerMs = $timerMs;
    }

    public function getBgPls(): ?int
    {
        return $this->bgPls;
    }

    public function setBgPls(?int $bgPls): void
    {
        $this->bgPls = $bgPls;
    }

    public function getPlsLabel(): string
    {
        return $this->plsLabel;
    }

    public function setPlsLabel(string $plsLabel): void
    {
        $this->plsLabel = $plsLabel;
        $this->innerHtml['pls'] = $plsLabel;
    }

    public function getAliveNum(): int
    {
        return $this->aliveNum;
    }

    public function setAliveNum(int $aliveNum): void
    {
        $this->aliveNum = $aliveNum;
        $this->innerHtml['anum'] = (string)$aliveNum;
    }

    public function getNoticeHtml(): string
    {
        return $this->noticeHtml;
    }

    public function setNoticeHtml(string $noticeHtml): void
    {
        $this->noticeHtml = $noticeHtml;
        $this->innerHtml['notice'] = $noticeHtml;
    }

    public function getErrorHtml(): ?string
    {
        return $this->errorHtml;
    }

    public function setErrorHtml(?string $errorHtml): void
    {
        $this->errorHtml = $errorHtml;
        if ($errorHtml !== null) {
            $this->innerHtml['error'] = $errorHtml;
        }
    }

    public function getBgmHtml(): ?string
    {
        return $this->bgmHtml;
    }

    public function setBgmHtml(?string $bgmHtml): void
    {
        $this->bgmHtml = $bgmHtml;
        if ($bgmHtml !== null && $bgmHtml !== '') {
            $this->innerHtml['ingamebgm'] = $bgmHtml;
        }
    }

    public function getTeamId(): string
    {
        return $this->teamId;
    }

    public function setTeamId(string $teamId): void
    {
        $this->teamId = $teamId;
        $this->values['teamID'] = $teamId;
    }

    public function getChatTypeHtml(): string
    {
        return $this->chatTypeHtml;
    }

    public function setChatTypeHtml(string $chatTypeHtml): void
    {
        $this->chatTypeHtml = $chatTypeHtml;
        $this->innerHtml['chattype'] = $chatTypeHtml;
    }
}
