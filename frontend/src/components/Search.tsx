
import { useState } from 'react';
import {
  TextField,
  Button,
  Card,
  CardContent,
  Typography,
  CircularProgress,
  Alert,
  Box,
} from '@mui/material';

interface SearchResult {
  verse: {
    id: string;
    chapter_id: number;
    verse_number: number;
    sanskrit: string;
    transliteration: string;
    english: string;
    hindi: string;
  };
  similarity_score: number;
}

const Search = () => {
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleSearch = async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await fetch(`/api/v1/semantic-search?query=${query}`);
      if (!response.ok) {
        throw new Error(`Failed to fetch search results: ${response.status} ${response.statusText}`);
      }
      const data = await response.json();
      console.log('Search results:', data);
      
      // Handle the response structure: {results: Array}
      if (data && data.results && Array.isArray(data.results)) {
        setResults(data.results);
      } else if (Array.isArray(data)) {
        // Fallback: if data is directly an array
        setResults(data);
      } else {
        console.error('Search response is not in expected format:', data);
        setError('Invalid data format received from server');
        setResults([]);
      }
    } catch (error) {
      console.error('Search error:', error);
      setError((error as Error).message);
      setResults([]);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Box sx={{ mb: 4 }}>
      <Box sx={{ display: 'flex', alignItems: 'center', mb: 2 }}>
        <TextField
          label="Search for verses"
          variant="outlined"
          fullWidth
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <Button
          variant="contained"
          onClick={handleSearch}
          disabled={loading}
          sx={{ ml: 2, height: '56px' }}
        >
          Search
        </Button>
      </Box>
      {loading && <CircularProgress sx={{ mt: 2 }} />}
      {error && (
        <Alert severity="error" sx={{ mt: 2 }}>
          {error}
        </Alert>
      )}
      {Array.isArray(results) && results.length > 0 && (
        <Box sx={{ mt: 4 }}>
          <Typography variant="h5" sx={{ mb: 2 }}>
            Search Results
          </Typography>
          {results.map((result) => (
            <Card key={result.verse.id} sx={{ mb: 2 }}>
              <CardContent>
                <Typography variant="h6">
                  Chapter {result.verse.chapter_id}, Verse {result.verse.verse_number}
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
                  Similarity Score: {(result.similarity_score * 100).toFixed(1)}%
                </Typography>
                <Typography variant="body1" sx={{ mt: 1, fontStyle: 'italic' }}>
                  {result.verse.sanskrit}
                </Typography>
                <Typography variant="body1" sx={{ mt: 1 }}>
                  {result.verse.transliteration}
                </Typography>
                <Typography variant="body1" sx={{ mt: 1 }}>
                  {result.verse.english}
                </Typography>
                <Typography variant="body1" sx={{ mt: 1 }}>
                  {result.verse.hindi}
                </Typography>
              </CardContent>
            </Card>
          ))}
        </Box>
      )}
    </Box>
  );
};

export default Search;


