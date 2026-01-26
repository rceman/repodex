<script lang="ts">
  export let projects: ProjectEntry[];
  export let draftName = "";
  export let panelMode: "add" | null;
  function handleSelect(project: ProjectEntry): void {
  }
  const submit = async (evt: SubmitEvent): Promise<void> => {
  };
</script>

<script context="module">
  const load = async () => {
  };
</script>

{#each projects as project}
  <FolderOpen size={14} foo={bar+baz} />
{/each}

{#if warning}
<button
  id="panel"
  class="card primary {activeProjectId === project.id ? 'is-active' : ''}"
  on:click={() => handleSelect(project.id)}
  on:keydown|capture={(event) => handleTabKey(event, project.id)}
  role="button"
  tabindex="0"
  placeholder="Project name"
  value={draftName}
  data-test="foo bar"
>
  <input class="input" on:input={handleInput} onclick={handleSelect} />
</button>
{/if}

<style>
  .card.primary {
    color: red;
  }
  .panel, .panel--active {
    margin: 0;
  }
</style>
