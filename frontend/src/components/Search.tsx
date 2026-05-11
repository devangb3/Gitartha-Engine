import { useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Divider,
  Paper,
  Slider,
  Stack,
  TextField,
  ToggleButton,
  ToggleButtonGroup,
  Typography,
} from '@mui/material';
import ArticleOutlinedIcon from '@mui/icons-material/ArticleOutlined';
import SearchIcon from '@mui/icons-material/Search';
import TuneIcon from '@mui/icons-material/Tune';

type SearchMode = 'hybrid' | 'semantic' | 'ask';

interface Verse {
  id: string;
  chapter_id: number;
  verse_number: number;
  sanskrit: string;
  transliteration: string;
  english: string;
  hindi: string;
}

interface SearchResult {
  verse: Verse;
  source?: string;
  hybrid_score?: number;
  keyword_rank?: number;
  semantic_rank?: number;
  keyword_score?: number;
  semantic_score?: number;
  similarity_score?: number;
}

interface SearchResponse {
  query?: string;
  mode?: string;
  latency_ms?: number;
  answer?: string;
  results?: SearchResult[];
  citations?: SearchResult[];
  weights?: {
    keyword: number;
    semantic: number;
  };
}

const scoreLabel = (result: SearchResult) => {
  if (typeof result.similarity_score === 'number') {
    return `${(result.similarity_score * 100).toFixed(1)}% semantic`;
  }
  if (typeof result.hybrid_score === 'number') {
    return `${result.hybrid_score.toFixed(4)} hybrid`;
  }
  return 'ranked';
};

const resultRankLabel = (result: SearchResult) => {
  const labels = [];
  if (typeof result.keyword_rank === 'number') labels.push(`keyword #${result.keyword_rank}`);
  if (typeof result.semantic_rank === 'number') labels.push(`semantic #${result.semantic_rank}`);
  return labels.join(' / ');
};

const Search = () => {
  const [query, setQuery] = useState('perform duty without attachment');
  const [mode, setMode] = useState<SearchMode>('hybrid');
  const [keywordWeight, setKeywordWeight] = useState(35);
  const [response, setResponse] = useState<SearchResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const results = response?.results ?? response?.citations ?? [];
  const semanticWeight = 100 - keywordWeight;

  const handleSearch = async () => {
    const trimmedQuery = query.trim();
    if (trimmedQuery.length < 3) {
      setError('Query must be at least 3 characters.');
      setResultsEmpty();
      return;
    }

    setLoading(true);
    setError(null);

    try {
      const params = new URLSearchParams({
        query: trimmedQuery,
        limit: mode === 'ask' ? '5' : '8',
        lang: 'en',
      });
      if (mode === 'hybrid') {
        params.set('keyword_weight', (keywordWeight / 100).toFixed(2));
        params.set('semantic_weight', (semanticWeight / 100).toFixed(2));
      }

      const endpoint = mode === 'ask' ? '/api/v1/ask' : `/api/v1/${mode}-search`;
      const searchResponse = await fetch(`${endpoint}?${params.toString()}`);
      if (!searchResponse.ok) {
        throw new Error(`Search failed: ${searchResponse.status} ${searchResponse.statusText}`);
      }

      const data = (await searchResponse.json()) as SearchResponse;
      setResponse(data);
    } catch (requestError) {
      setError((requestError as Error).message);
      setResultsEmpty();
    } finally {
      setLoading(false);
    }
  };

  const setResultsEmpty = () => {
    setResponse({ results: [] });
  };

  return (
    <Box sx={{ mb: 4 }}>
      <Paper
        elevation={0}
        sx={{
          border: '1px solid',
          borderColor: 'divider',
          p: { xs: 2, md: 3 },
          mb: 3,
        }}
      >
        <Stack spacing={2.5}>
          <Stack
            direction={{ xs: 'column', md: 'row' }}
            spacing={2}
            sx={{ alignItems: { xs: 'stretch', md: 'center' } }}
          >
            <TextField
              label="Search query"
              variant="outlined"
              fullWidth
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter') handleSearch();
              }}
            />
            <Button
              variant="contained"
              onClick={handleSearch}
              disabled={loading}
              startIcon={loading ? <CircularProgress color="inherit" size={18} /> : <SearchIcon />}
              sx={{ minHeight: 56, px: 3 }}
            >
              Search
            </Button>
          </Stack>

          <Stack
            direction={{ xs: 'column', md: 'row' }}
            spacing={2}
            sx={{ alignItems: { xs: 'stretch', md: 'center' }, justifyContent: 'space-between' }}
          >
            <ToggleButtonGroup
              exclusive
              value={mode}
              onChange={(_, value: SearchMode | null) => {
                if (value) setMode(value);
              }}
              size="small"
            >
              <ToggleButton value="hybrid">
                <TuneIcon fontSize="small" sx={{ mr: 1 }} />
                Hybrid
              </ToggleButton>
              <ToggleButton value="semantic">
                <SearchIcon fontSize="small" sx={{ mr: 1 }} />
                Semantic
              </ToggleButton>
              <ToggleButton value="ask">
                <ArticleOutlinedIcon fontSize="small" sx={{ mr: 1 }} />
                Ask
              </ToggleButton>
            </ToggleButtonGroup>

            {mode === 'hybrid' && (
              <Box sx={{ minWidth: { xs: '100%', md: 320 } }}>
                <Stack direction="row" spacing={1} sx={{ alignItems: 'center', mb: 0.5 }}>
                  <Chip size="small" label={`Keyword ${keywordWeight}%`} />
                  <Chip size="small" label={`Semantic ${semanticWeight}%`} />
                </Stack>
                <Slider
                  value={keywordWeight}
                  min={0}
                  max={100}
                  step={5}
                  onChange={(_, value) => setKeywordWeight(value as number)}
                  aria-label="Keyword weight"
                />
              </Box>
            )}
          </Stack>
        </Stack>
      </Paper>

      {error && (
        <Alert severity="error" sx={{ mb: 3 }}>
          {error}
        </Alert>
      )}

      {response && (
        <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap', gap: 1, mb: 2 }}>
          <Chip label={`${results.length} results`} />
          {typeof response.latency_ms === 'number' && (
            <Chip label={`${response.latency_ms.toFixed(1)} ms`} />
          )}
          {response.mode && <Chip label={response.mode} />}
        </Stack>
      )}

      {response?.answer && (
        <Paper
          elevation={0}
          sx={{ border: '1px solid', borderColor: 'divider', p: 2.5, mb: 3 }}
        >
          <Typography variant="subtitle2" color="text.secondary" sx={{ mb: 1 }}>
            Extractive Answer
          </Typography>
          <Typography variant="body1">{response.answer}</Typography>
        </Paper>
      )}

      {results.length > 0 && (
        <Stack spacing={2}>
          {results.map((result) => (
            <Card key={result.verse.id} variant="outlined">
              <CardContent>
                <Stack
                  direction={{ xs: 'column', sm: 'row' }}
                  spacing={1}
                  sx={{ justifyContent: 'space-between', alignItems: { xs: 'flex-start', sm: 'center' } }}
                >
                  <Typography variant="h6">
                    Chapter {result.verse.chapter_id}, Verse {result.verse.verse_number}
                  </Typography>
                  <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap', gap: 1 }}>
                    {result.source && <Chip size="small" label={result.source} />}
                    <Chip size="small" label={scoreLabel(result)} />
                  </Stack>
                </Stack>

                {resultRankLabel(result) && (
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                    {resultRankLabel(result)}
                  </Typography>
                )}

                <Divider sx={{ my: 2 }} />

                <Typography variant="body1" sx={{ fontStyle: 'italic', mb: 1 }}>
                  {result.verse.sanskrit}
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
                  {result.verse.transliteration}
                </Typography>
                <Typography variant="body1" sx={{ mb: 1 }}>
                  {result.verse.english}
                </Typography>
                <Typography variant="body1">{result.verse.hindi}</Typography>
              </CardContent>
            </Card>
          ))}
        </Stack>
      )}
    </Box>
  );
};

export default Search;
