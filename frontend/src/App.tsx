import { BrowserRouter as Router, Route, Routes } from 'react-router-dom';
import Chapters from './components/Chapters';
import Verse from './components/Verse';
import Search from './components/Search';
import Layout from './components/Layout';

function App() {
  return (
    <Router>
      <Layout>
        <Routes>
          <Route
            path="/"
            element={
              <div style={{ padding: '0.5rem' }}>
                <Search />
                <Chapters />
              </div>
            }
          />
          <Route path="/chapters/:chapterNumber" element={<Verse />} />
        </Routes>
      </Layout>
    </Router>
  );
}

export default App;