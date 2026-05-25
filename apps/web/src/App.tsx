import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { Home } from './pages/Home';
import { Player } from './pages/Player';
import { MyVideos } from './pages/MyVideos';

function App() {
  return (
    <Router>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/video/:id" element={<Player />} />
        <Route path="/my-videos" element={<MyVideos />} />
      </Routes>
    </Router>
  );
}

export default App;
