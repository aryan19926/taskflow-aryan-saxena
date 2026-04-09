import {
  DndContext,
  PointerSensor,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";
import clsx from "clsx";
import type { Task } from "@/types";

const COL_PREFIX = "col-";

const STATUSES: Task["status"][] = ["todo", "in_progress", "done"];

function label(s: Task["status"]): string {
  return s.replace("_", " ");
}

function Column({
  status,
  children,
}: {
  status: Task["status"];
  children: React.ReactNode;
}) {
  const { setNodeRef, isOver } = useDroppable({ id: `${COL_PREFIX}${status}` });
  return (
    <div
      ref={setNodeRef}
      className={clsx(
        "flex min-h-[220px] flex-col rounded-xl border border-dashed p-2 transition-colors sm:min-h-[280px]",
        isOver ? "border-brand bg-brand/5" : "border-stone-300 bg-surface-muted/50 dark:border-stone-600",
      )}
    >
      <h3 className="mb-2 px-1 text-xs font-semibold uppercase tracking-wide text-ink-muted">
        {label(status)}
      </h3>
      <div className="flex flex-1 flex-col gap-2">{children}</div>
    </div>
  );
}

function TaskCard({
  task,
  onEdit,
}: {
  task: Task;
  onEdit: (t: Task) => void;
}) {
  const { attributes, listeners, setNodeRef, transform, isDragging } = useDraggable({
    id: task.id,
  });
  const style = transform
    ? { transform: `translate3d(${transform.x}px, ${transform.y}px, 0)` }
    : undefined;

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={clsx(
        "flex gap-2 rounded-lg border border-stone-200 bg-surface p-2 shadow-sm dark:border-stone-700",
        isDragging && "z-10 opacity-90 shadow-lg",
      )}
    >
      <button
        type="button"
        className="shrink-0 cursor-grab touch-none px-1 text-lg leading-none text-ink-muted hover:text-ink active:cursor-grabbing"
        aria-label="Drag to change status"
        {...listeners}
        {...attributes}
      >
        ⠿
      </button>
      <div className="min-w-0 flex-1">
        <button
          type="button"
          onClick={() => onEdit(task)}
          className="w-full text-left font-medium text-ink hover:underline"
        >
          {task.title}
        </button>
        <div className="mt-1 flex flex-wrap gap-1 text-[10px] text-ink-muted">
          <span
            className={clsx(
              "rounded px-1.5 py-0.5",
              task.priority === "high" && "bg-red-100 text-red-800 dark:bg-red-950/60 dark:text-red-200",
              task.priority === "medium" &&
                "bg-amber-100 text-amber-900 dark:bg-amber-950/50 dark:text-amber-100",
              task.priority === "low" && "bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-200",
            )}
          >
            {task.priority}
          </span>
          {task.due_date && <span>Due {task.due_date}</span>}
        </div>
      </div>
    </div>
  );
}

export function TaskBoard({
  tasks,
  onStatusChange,
  onEdit,
}: {
  tasks: Task[];
  onStatusChange: (taskId: string, status: Task["status"]) => void;
  onEdit: (t: Task) => void;
}) {
  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: { distance: 6 },
    }),
  );

  const byStatus = STATUSES.map((s) => ({
    status: s,
    items: tasks.filter((t) => t.status === s),
  }));

  function handleDragEnd(e: DragEndEvent) {
    const { active, over } = e;
    if (!over) return;
    const task = tasks.find((t) => t.id === String(active.id));
    if (!task) return;
    const oid = String(over.id);
    let next: Task["status"] | null = null;
    if (oid.startsWith(COL_PREFIX)) {
      next = oid.slice(COL_PREFIX.length) as Task["status"];
    } else {
      const overTask = tasks.find((t) => t.id === oid);
      if (overTask) next = overTask.status;
    }
    if (next && STATUSES.includes(next) && next !== task.status) {
      onStatusChange(task.id, next);
    }
  }

  return (
    <DndContext sensors={sensors} onDragEnd={handleDragEnd}>
      <div className="mt-6 grid grid-cols-1 gap-4 md:grid-cols-3">
        {byStatus.map(({ status, items }) => (
          <Column key={status} status={status}>
            {items.map((t) => (
              <TaskCard key={t.id} task={t} onEdit={onEdit} />
            ))}
          </Column>
        ))}
      </div>
    </DndContext>
  );
}
