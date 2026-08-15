<script>
  import Dashboard from './pages/Dashboard.svelte'
  import Rooms from './pages/Rooms.svelte'
  import Contracts from './pages/Contracts.svelte'
  import Bills from './pages/Bills.svelte'
  import Repairs from './pages/Repairs.svelte'
  import Statistics from './pages/Statistics.svelte'
  import ReminderBanner from './components/ReminderBanner.svelte'

  let currentPage = 'dashboard'
  let selectedContractId = null
  const menuItems = [
    { id: 'dashboard', label: '房源总览', icon: '🏠' },
    { id: 'rooms', label: '房间管理', icon: '🚪' },
    { id: 'contracts', label: '合同管理', icon: '📄' },
    { id: 'bills', label: '账单管理', icon: '💰' },
    { id: 'repairs', label: '维修工单', icon: '🔧' },
    { id: 'statistics', label: '收支报表', icon: '📊' }
  ]

  function handleNavigate(page, contractId = null) {
    currentPage = page
    selectedContractId = contractId
  }
</script>

<div style="display: flex; flex-direction: column; min-height: 100vh;">
  <ReminderBanner onNavigate={handleNavigate} />
  
  <div style="display: flex; flex: 1;">
    <aside style="width: 240px; background: #2c3e50; color: white; padding: 20px 0; flex-shrink: 0;">
      <h2 style="padding: 0 20px 30px; font-size: 20px;">租房管理系统</h2>
      <nav>
        {#each menuItems as item}
          <div 
            style="padding: 15px 20px; cursor: pointer; display: flex; align-items: center; gap: 12px; background: {currentPage === item.id ? '#3498db' : 'transparent'}"
            on:click={() => handleNavigate(item.id)}
          >
            <span style="font-size: 20px;">{item.icon}</span>
            <span>{item.label}</span>
          </div>
        {/each}
      </nav>
    </aside>

    <main style="flex: 1; padding: 30px; overflow-y: auto;">
      {#if currentPage === 'dashboard'}
        <Dashboard />
      {:else if currentPage === 'rooms'}
        <Rooms />
      {:else if currentPage === 'contracts'}
        <Contracts selectedContractId={selectedContractId} onClearSelection={() => selectedContractId = null} />
      {:else if currentPage === 'bills'}
        <Bills />
      {:else if currentPage === 'repairs'}
        <Repairs />
      {:else if currentPage === 'statistics'}
        <Statistics />
      {/if}
    </main>
  </div>
</div>
