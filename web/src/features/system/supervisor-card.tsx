import type { SupervisorStatus } from '@/shared/api/types'
import { ArrowDownToLineIcon, RotateCcwIcon, UndoIcon } from 'lucide-react'
import { toast } from 'sonner'
import { useSupervisor, useSupervisorActions } from '@/shared/api/queries'
import { Alert, AlertDescription } from '@/shared/components/ui/alert'
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle, AlertDialogTrigger } from '@/shared/components/ui/alert-dialog'
import { Badge } from '@/shared/components/ui/badge'
import { Button } from '@/shared/components/ui/button'
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/components/ui/card'
import { Skeleton } from '@/shared/components/ui/skeleton'
import { formatTime } from '@/shared/lib/format'
import { errorMessage } from '@/shared/lib/http'

const statusLabels: Record<string, string> = {
  'starting': '启动中',
  'running': '运行中',
  'held': '已暂停',
  'updating': '升级中',
  'rolling-back': '回滚中',
  'stopping': '停止中',
  'stopped': '已停止',
  'error': '错误',
}

/** Version and upgrade, driven by the lode supervisor (api.md §4.14). */
export function SupervisorCard() {
  const supervisor = useSupervisor()
  const { upgrade, rollback, restart } = useSupervisorActions()
  const s = supervisor.data
  const busy = upgrade.isPending || rollback.isPending || restart.isPending
  const run = (label: string, fn: () => Promise<unknown>) => () => {
    void fn().then(
      () => toast.success(`${label}已提交，服务会重启`),
      (e: unknown) => toast.error(errorMessage(e)),
    )
  }
  return (
    <Card>
      <CardHeader>
        <CardTitle>版本与升级</CardTitle>
        <CardDescription>
          {s ? (s.supervised ? '由 lode 下载、校验、安装并重启；失败会自动回滚。' : '当前不由 lode 托管，只显示版本。') : '加载中…'}
        </CardDescription>
        {s?.supervised && (
          <CardAction className="flex flex-wrap gap-2">
            <Confirm
              trigger={(
                <Button size="sm" disabled={busy || !s.has_update}>
                  <ArrowDownToLineIcon />
                  {s.has_update ? `升级到 ${s.available}` : '已是最新'}
                </Button>
              )}
              title={`升级到 ${s.available ?? '最新版本'}？`}
              description="lode 会下载并安装新版本，然后重启服务，期间接口会短暂中断。"
              onConfirm={run('升级', () => upgrade.mutateAsync(undefined))}
            />
            <Confirm
              trigger={(
                <Button variant="outline" size="sm" disabled={busy || !s.last_good || s.last_good === s.current}>
                  <UndoIcon />
                  {s.last_good ? `回滚到 ${s.last_good}` : '无可回滚版本'}
                </Button>
              )}
              title={`回滚到 ${s.last_good}？`}
              description="装回上一个正常运行过的版本，然后重启服务。"
              onConfirm={run('回滚', () => rollback.mutateAsync(undefined))}
            />
            <Confirm
              trigger={(
                <Button variant="outline" size="sm" disabled={busy}>
                  <RotateCcwIcon />
                  重启
                </Button>
              )}
              title="重启服务？"
              description="lode 会停止当前进程并重新启动同一个版本。"
              onConfirm={run('重启', () => restart.mutateAsync())}
            />
          </CardAction>
        )}
      </CardHeader>
      <CardContent className="flex flex-col gap-3 text-sm">
        {supervisor.isLoading && <Skeleton className="h-16" />}
        {supervisor.error && (
          <Alert variant="destructive">
            <AlertDescription>{errorMessage(supervisor.error)}</AlertDescription>
          </Alert>
        )}
        {s && <Details status={s} />}
      </CardContent>
    </Card>
  )
}

function Details({ status: s }: { status: SupervisorStatus }) {
  const rows: [string, string][] = [
    ['运行中的版本', s.current || s.version],
    ...(s.supervised
      ? [
          ['lode 状态', statusLabels[s.status ?? ''] ?? s.status ?? '—'] as [string, string],
          ['可升级版本', s.has_update ? (s.available ?? '') : '无'] as [string, string],
          ['上一个正常版本', s.last_good || '—'] as [string, string],
          ['通道', s.channel || '—'] as [string, string],
          ['上次检查', formatTime(s.last_check) || '—'] as [string, string],
        ]
      : []),
  ]
  return (
    <>
      <dl className="grid grid-cols-[8rem_1fr] gap-x-3 gap-y-1.5">
        {rows.map(([k, v]) => (
          <div key={k} className="contents">
            <dt className="text-muted-foreground">{k}</dt>
            <dd className="min-w-0 break-all">{v}</dd>
          </div>
        ))}
      </dl>
      {s.target && (
        <p className="text-muted-foreground">
          正在切换到
          {' '}
          {s.target}
          …
        </p>
      )}
      {s.last_error && (
        <Alert variant="destructive">
          <AlertDescription>{s.last_error}</AlertDescription>
        </Alert>
      )}
      {s.history.length > 0 && (
        <ul className="flex flex-wrap gap-1">
          {s.history.slice(-6).map(h => (
            <li key={`${h.version}/${h.at ?? ''}`}>
              <Badge variant={h.result === 'bad' ? 'destructive' : 'outline'}>{`${h.version}${h.at ? ` · ${formatTime(h.at)}` : ''}`}</Badge>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}

function Confirm({ trigger, title, description, onConfirm }: { trigger: React.ReactElement, title: string, description: string, onConfirm: () => void }) {
  return (
    <AlertDialog>
      <AlertDialogTrigger render={trigger} />
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction onClick={onConfirm}>确认</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
