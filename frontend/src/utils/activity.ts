/** Marker shown beside an AI activity of the given type; unknown types get a bullet. */
export function activityEmoji(type: string): string {
  const marks: Record<string, string> = {
    message: '💬',
    tool_use: '🔧',
    thinking: '🧠',
    file_edit: '📝',
    generation: '✨',
  };
  return marks[type] ?? '•';
}
