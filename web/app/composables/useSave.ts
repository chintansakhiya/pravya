/** Runs a save once at a time and keeps its error message for the form */
export function useSave() {
  const saving = ref(false)
  const problem = ref('')

  async function save(work: () => Promise<void>) {
    if (saving.value) return
    saving.value = true
    problem.value = ''
    try {
      await work()
    }
    catch (err) {
      problem.value = errorText(err)
    }
    finally {
      saving.value = false
    }
  }
  return { saving, problem, save }
}
