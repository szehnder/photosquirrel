<script lang="ts">
  import { Router, Route } from 'svelte-routing';
  import Layout from './routes/+layout.svelte';
  import Home from './routes/+page.svelte';
  import Test from './routes/test/+page.svelte';
  import './styles/skeleton.css';
</script>

<Router>
  <Layout>
    <Route path="/" component={Home} />
    <Route path="/test" component={Test} />
  </Layout>
</Router>

<style>
  :global(html, body) {
    margin: 0;
    padding: 0;
    height: 100%;
    width: 100%;
  }
</style>
