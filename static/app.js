// Global State Variables
let appData = {
    teams: [],
    matches: [],
    simResults: [],
    lastUpdated: null
};

// API Endpoints
const API_STATE = '/api/state';
const API_MATCHES = '/api/matches';
const API_PREDICT = '/api/predict';

// Initialize App
document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    initSubTabs();
    initFilters();
    initSandbox();
    
    // Fetch initial data
    refreshData();
    
    // Set up periodic refresh every 20 seconds for live updates
    setInterval(refreshData, 20000);
});

// Navigation Tabs Logic
function initTabs() {
    const tabButtons = document.querySelectorAll('.tab-btn');
    const tabContents = document.querySelectorAll('.tab-content');

    tabButtons.forEach(btn => {
        btn.addEventListener('click', () => {
            const tabName = btn.dataset.tab;
            
            tabButtons.forEach(b => b.classList.remove('active'));
            tabContents.forEach(c => c.classList.remove('active'));
            
            btn.classList.add('active');
            document.getElementById(`tab-${tabName}`).classList.add('active');
        });
    });
}

// Fixture Filtering Logic
function initFilters() {
    const filterButtons = document.querySelectorAll('.filter-btn');
    filterButtons.forEach(btn => {
        btn.addEventListener('click', () => {
            filterButtons.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            
            renderMatches(btn.dataset.filter);
        });
    });
}

// Sandbox Form Initialization
function initSandbox() {
    const runBtn = document.getElementById('run-sandbox-btn');
    runBtn.addEventListener('click', runCustomPrediction);
}

// Fetch all necessary data from the Go API
async function refreshData() {
    try {
        // Show status as updating
        document.getElementById('status-badge').className = 'badge badge-live';
        document.getElementById('status-text').innerText = 'Actualizando...';

        const stateRes = await fetch(API_STATE);
        const stateData = await stateRes.json();
        
        appData.teams = stateData.teams;
        appData.simResults = stateData.sim_results;
        appData.lastUpdated = stateData.last_updated;

        const matchesRes = await fetch(API_MATCHES);
        appData.matches = await matchesRes.json();

        // Update UI
        updateKPIs();
        renderMatches(getActiveFilter());
        renderRankings();
        renderSimulationTable();
        populateSandboxDropdowns();
        renderTournamentFixture();

        // Status Badge Reset
        document.getElementById('status-badge').className = 'badge badge-live';
        document.getElementById('status-text').innerText = 'En Vivo';
        
        const date = new Date(appData.lastUpdated);
        document.getElementById('last-update-time').innerText = date.toLocaleTimeString();

    } catch (error) {
        console.error('Error updating oracle data:', error);
        document.getElementById('status-badge').className = 'badge';
        document.getElementById('status-text').innerText = 'Desconectado';
    }
}

// Get the currently selected match filter
function getActiveFilter() {
    const activeBtn = document.querySelector('.filter-btn.active');
    return activeBtn ? activeBtn.dataset.filter : 'all';
}

// Update Top KPI metrics in Dashboard
function updateKPIs() {
    // 1. Played matches
    const played = appData.matches.filter(m => m.finished === 'TRUE' || m.time_elapsed === 'finished').length;
    document.getElementById('kpi-played').innerText = played;

    // 2. Favorite
    if (appData.simResults && appData.simResults.length > 0) {
        const topFav = appData.simResults[0];
        const probPct = (topFav.prob_champion * 100).toFixed(1);
        document.getElementById('kpi-favorite').innerText = `${topFav.team_name} (${probPct}%)`;
    }

    // 3. Average Goals
    let totalGoals = 0;
    let finishedMatches = 0;
    appData.matches.forEach(m => {
        if (m.finished === 'TRUE' || m.time_elapsed === 'finished') {
            totalGoals += (parseInt(m.home_score) || 0) + (parseInt(m.away_score) || 0);
            finishedMatches++;
        }
    });
    const avg = finishedMatches > 0 ? (totalGoals / finishedMatches).toFixed(2) : '0.00';
    document.getElementById('kpi-goals').innerText = avg;

    // 4. Top Elo
    if (appData.teams && appData.teams.length > 0) {
        const sortedTeams = [...appData.teams].sort((a, b) => b.elo - a.elo);
        document.getElementById('kpi-top-elo').innerText = `${sortedTeams[0].name_en} (${Math.round(sortedTeams[0].elo)})`;
    }
}

// Render Matches Tab
function renderMatches(filter) {
    const container = document.getElementById('fixtures-container');
    container.innerHTML = '';

    let filtered = appData.matches;
    if (filter === 'finished') {
        filtered = appData.matches.filter(m => m.finished === 'TRUE' || m.time_elapsed === 'finished');
        // Sort by ID descending (most recent match played first)
        filtered.sort((a, b) => parseInt(b.id) - parseInt(a.id));
    } else if (filter === 'upcoming') {
        filtered = appData.matches.filter(m => m.finished === 'FALSE' && m.time_elapsed === 'notstarted');
    } else if (filter === 'live') {
        filtered = appData.matches.filter(m => m.finished === 'FALSE' && m.time_elapsed !== 'notstarted');
    }

    if (filtered.length === 0) {
        container.innerHTML = `<div class="loader">No hay partidos que coincidan con el filtro.</div>`;
        return;
    }

    // Group matches by Matchday or Stage for cleaner layout
    let grouped = {};
    filtered.forEach(m => {
        let key = m.type === 'group' ? `Fecha ${m.matchday}` : getStageDisplayName(m.type);
        if (!grouped[key]) grouped[key] = [];
        grouped[key].push(m);
    });

    for (let key in grouped) {
        const section = document.createElement('div');
        section.className = 'fixtures-group-section';
        section.innerHTML = `<h3 class="fixtures-group-title" style="font-family: var(--font-heading); margin: 1.5rem 0 0.8rem 0; font-size: 1.1rem; color: var(--accent-gold); text-transform: uppercase;">${key}</h3>`;
        
        const sectionList = document.createElement('div');
        sectionList.className = 'fixtures-grid';

        grouped[key].forEach(m => {
            const card = document.createElement('div');
            card.className = 'fixture-card';

            const isFinished = m.finished === 'TRUE' || m.time_elapsed === 'finished';
            const isLive = m.finished === 'FALSE' && m.time_elapsed !== 'notstarted';

            let homeName = m.home_team_name_en || translatePlaceholderLabel(m.home_team_label);
            let awayName = m.away_team_name_en || translatePlaceholderLabel(m.away_team_label);

            let homeFlagHTML = '';
            let awayFlagHTML = '';

            const homeTeamObj = appData.teams.find(t => t.name_en === homeName);
            const awayTeamObj = appData.teams.find(t => t.name_en === awayName);

            if (homeTeamObj) homeFlagHTML = `<img src="${homeTeamObj.flag}" class="team-flag" alt="${homeName}">`;
            if (awayTeamObj) awayFlagHTML = `<img src="${awayTeamObj.flag}" class="team-flag" alt="${awayName}">`;

            let scoreHTML = `<div class="score-display">vs</div>`;
            if (isFinished || isLive) {
                scoreHTML = `<div class="score-display">${m.home_score} - ${m.away_score}</div>`;
            }

            let stageBadge = `<span class="match-stage-badge">${getStageDisplayName(m.type)}</span>`;
            if (isLive) {
                stageBadge = `<span class="match-stage-badge live"><span class="pulse-dot"></span> EN VIVO</span>`;
            } else if (isFinished) {
                stageBadge = `<span class="match-stage-badge">Finalizado</span>`;
            }

            // Predictions details
            let predictionHTML = '';
            if (m.prediction && m.prediction.prob_home_win > 0) {
                const pred = m.prediction;
                const winAPct = (pred.prob_home_win * 100).toFixed(0);
                const drawPct = (pred.prob_draw * 100).toFixed(0);
                const winBPct = (pred.prob_away_win * 100).toFixed(0);

                let expectedText = '';
                if (isFinished) {
                    expectedText = `Predicción Original: `;
                } else {
                    expectedText = `Predicción Oráculo: `;
                }

                let maxProb = Math.max(pred.prob_home_win, pred.prob_draw, pred.prob_away_win);
                let predOutcome = '';
                if (maxProb === pred.prob_home_win) {
                    predOutcome = `<span class="win-a-text">Gana ${homeName} (${winAPct}%)</span>`;
                } else if (maxProb === pred.prob_away_win) {
                    predOutcome = `<span class="win-b-text">Gana ${awayName} (${winBPct}%)</span>`;
                } else {
                    predOutcome = `<span class="draw-text">Empate (${drawPct}%)</span>`;
                }

                let topScoreText = '';
                if (pred.top_scores && pred.top_scores.length > 0) {
                    const topS = pred.top_scores[0];
                    topScoreText = `<span class="most-likely-score">Marcador más probable: <strong>${topS.home_goals} - ${topS.away_goals}</strong> (${(topS.prob * 100).toFixed(1)}%)</span>`;
                }

                predictionHTML = `
                    <div class="fixture-prediction">
                        <div class="pred-summary-text">${expectedText}${predOutcome}</div>
                        <div class="pred-bar-mini">
                            <div class="pred-segment win-a" style="width: ${winAPct}%;" title="Gana Local: ${winAPct}%"></div>
                            <div class="pred-segment draw" style="width: ${drawPct}%;" title="Empate: ${drawPct}%"></div>
                            <div class="pred-segment win-b" style="width: ${winBPct}%;" title="Gana Visitante: ${winBPct}%"></div>
                        </div>
                        ${topScoreText}
                    </div>
                `;
            }

            card.innerHTML = `
                <!-- Home team -->
                <div class="team-container home">
                    <span class="team-name">${homeName}</span>
                    ${homeFlagHTML}
                </div>
                
                <!-- Score Center -->
                <div class="score-section">
                    ${scoreHTML}
                    ${stageBadge}
                </div>
                
                <!-- Away team -->
                <div class="team-container away">
                    ${awayFlagHTML}
                    <span class="team-name">${awayName}</span>
                </div>
                
                <!-- Predictions section if available -->
                ${predictionHTML}
            `;

            sectionList.appendChild(card);
        });

        section.appendChild(sectionList);
        container.appendChild(section);
    }
}

// Helper to render form history bubbles
function getFormBadgesHTML(history) {
    if (!history || history.length === 0) return '<span style="color: var(--text-secondary); font-size: 0.8rem;">-</span>';
    let html = '<div class="form-badges" style="display: flex; gap: 4px; justify-content: center;">';
    const last = history.slice(-3);
    last.forEach(pts => {
        if (pts === 3) {
            html += '<span style="width: 18px; height: 18px; border-radius: 50%; background: var(--win-green); color: #000; font-size: 0.65rem; font-weight: 800; display: flex; align-items: center; justify-content: center;" title="Victoria (3 pts)">V</span>';
        } else if (pts === 1) {
            html += '<span style="width: 18px; height: 18px; border-radius: 50%; background: var(--draw-gray); color: #fff; font-size: 0.65rem; font-weight: 800; display: flex; align-items: center; justify-content: center;" title="Empate (1 pt)">E</span>';
        } else {
            html += '<span style="width: 18px; height: 18px; border-radius: 50%; background: var(--loss-red); color: #fff; font-size: 0.65rem; font-weight: 800; display: flex; align-items: center; justify-content: center;" title="Derrota (0 pts)">D</span>';
        }
    });
    html += '</div>';
    return html;
}

// Helper to render sentiment badge
function getSentimentBadgeHTML(sentiment) {
    let cssClass = 'neutral';
    let text = 'Neutral';
    if (sentiment > 0.05) {
        cssClass = 'positive';
        text = `Alcista (+${sentiment.toFixed(2)})`;
    } else if (sentiment < -0.05) {
        cssClass = 'negative';
        text = `Bajista (${sentiment.toFixed(2)})`;
    } else {
        text = `Neutral (${sentiment.toFixed(2)})`;
    }
    return `<span class="sentiment-badge-large ${cssClass}" style="margin: 0; padding: 0.2rem 0.5rem; font-size: 0.75rem; border-radius: 4px;">${text}</span>`;
}

// Render rankings table
function renderRankings() {
    const container = document.getElementById('rankings-container');
    container.innerHTML = '';

    // Sort teams by Elo descending
    const sortedTeams = [...appData.teams].sort((a, b) => b.elo - a.elo);

    sortedTeams.forEach((t, index) => {
        const row = document.createElement('tr');
        
        const eloDiff = t.elo - t.initial_elo;
        let diffClass = 'neutral';
        let diffText = '0';
        if (eloDiff > 0.1) {
            diffClass = 'positive';
            diffText = `+${eloDiff.toFixed(0)}`;
        } else if (eloDiff < -0.1) {
            diffClass = 'negative';
            diffText = `${eloDiff.toFixed(0)}`;
        }

        row.innerHTML = `
            <td style="font-weight: 700;">${index + 1}</td>
            <td>
                <div class="team-container">
                    <img src="${t.flag}" class="team-flag" style="width: 25px; height: 17px;" alt="${t.name_en}">
                    <span class="team-name" style="font-size: 0.95rem;">${t.name_en}</span>
                </div>
            </td>
            <td>Grupo ${t.group}</td>
            <td class="text-right" style="color: var(--text-secondary);">${Math.round(t.initial_elo)}</td>
            <td class="text-right" style="font-weight: 700; color: var(--accent-cyan);">${Math.round(t.elo)}</td>
            <td class="text-center">${getFormBadgesHTML(t.form_history || [])}</td>
            <td class="text-center">${getSentimentBadgeHTML(t.news_sentiment)}</td>
            <td class="text-center"><span class="elo-change ${diffClass}">${diffText}</span></td>
        `;
        container.appendChild(row);
    });
}

// Render Monte Carlo simulation table
function renderSimulationTable() {
    const container = document.getElementById('oracle-container');
    container.innerHTML = '';

    if (!appData.simResults || appData.simResults.length === 0) {
        container.innerHTML = `<tr><td colspan="8" class="text-center">No hay datos de simulación disponibles.</td></tr>`;
        return;
    }

    appData.simResults.forEach(r => {
        const row = document.createElement('tr');
        
        const getPctStr = (val) => (val * 100).toFixed(1) + '%';
        const getProgressFill = (val) => {
            const w = (val * 100).toFixed(1);
            return `<div class="prob-fill" style="width: ${w}%;"></div>`;
        };

        row.innerHTML = `
            <td style="font-weight: 600;">
                <div class="team-container">
                    <img src="${r.flag}" class="team-flag" style="width: 25px; height: 17px;" alt="${r.team_name}">
                    <span class="team-name" style="font-size: 0.95rem;">${r.team_name}</span>
                </div>
            </td>
            <td>Grupo ${r.group}</td>
            
            <!-- R32 -->
            <td class="text-right prob-cell">
                ${getProgressFill(r.prob_r32)}
                <span>${getPctStr(r.prob_r32)}</span>
            </td>
            
            <!-- R16 -->
            <td class="text-right prob-cell">
                ${getProgressFill(r.prob_r16)}
                <span>${getPctStr(r.prob_r16)}</span>
            </td>
            
            <!-- QF -->
            <td class="text-right prob-cell">
                ${getProgressFill(r.prob_qf)}
                <span>${getPctStr(r.prob_qf)}</span>
            </td>
            
            <!-- SF -->
            <td class="text-right prob-cell">
                ${getProgressFill(r.prob_sf)}
                <span>${getPctStr(r.prob_sf)}</span>
            </td>
            
            <!-- Final -->
            <td class="text-right prob-cell">
                ${getProgressFill(r.prob_final)}
                <span>${getPctStr(r.prob_final)}</span>
            </td>
            
            <!-- Champion -->
            <td class="text-right prob-cell" style="color: var(--accent-gold); font-weight: 700;">
                <div class="prob-fill" style="width: ${(r.prob_champion * 100).toFixed(1)}%; background: rgba(255, 170, 0, 0.08); border-left-color: var(--accent-gold);"></div>
                <span>${getPctStr(r.prob_champion)}</span>
            </td>
        `;
        container.appendChild(row);
    });
}

// Populate Sandbox Team dropdowns
let dropdownsPopulated = false;
function populateSandboxDropdowns() {
    if (dropdownsPopulated || !appData.teams || appData.teams.length === 0) return;
    
    const selectA = document.getElementById('sandbox-team-a');
    const selectB = document.getElementById('sandbox-team-b');

    // Sort alphabetically by name
    const sorted = [...appData.teams].sort((a, b) => a.name_en.localeCompare(b.name_en));

    selectA.innerHTML = '';
    selectB.innerHTML = '';

    sorted.forEach(t => {
        const optA = document.createElement('option');
        optA.value = t.name_en;
        optA.innerText = t.name_en;
        
        const optB = document.createElement('option');
        optB.value = t.name_en;
        optB.innerText = t.name_en;

        selectA.appendChild(optA);
        selectB.appendChild(optB);
    });

    // Set default selections
    selectA.value = "Argentina";
    selectB.value = "Spain";

    dropdownsPopulated = true;
}

function getSentimentText(sentiment) {
    if (sentiment > 0.05) return `Alcista (+${sentiment.toFixed(2)})`;
    if (sentiment < -0.05) return `Bajista (${sentiment.toFixed(2)})`;
    return `Neutral (${sentiment.toFixed(2)})`;
}

function getSentimentClass(sentiment) {
    if (sentiment > 0.05) return 'positive';
    if (sentiment < -0.05) return 'negative';
    return 'neutral';
}

// Run head to head sandbox prediction
async function runCustomPrediction() {
    const teamA = document.getElementById('sandbox-team-a').value;
    const teamB = document.getElementById('sandbox-team-b').value;
    const isKO = document.getElementById('sandbox-ko').checked;

    if (teamA === teamB) {
        alert("¡Por favor, selecciona dos equipos diferentes!");
        return;
    }

    try {
        const runBtn = document.getElementById('run-sandbox-btn');
        runBtn.innerHTML = '<i class="fa-solid fa-circle-notch fa-spin"></i> Simulando...';
        runBtn.disabled = true;

        const res = await fetch(`${API_PREDICT}?home=${encodeURIComponent(teamA)}&away=${encodeURIComponent(teamB)}&knockout=${isKO}`);
        const pred = await res.json();

        // Populate Sandbox UI card
        document.getElementById('res-team-a-name').innerText = pred.home_team_name;
        document.getElementById('res-team-b-name').innerText = pred.away_team_name;
        document.getElementById('res-team-a-elo').innerText = `(${Math.round(pred.home_elo)} ELO)`;
        document.getElementById('res-team-b-elo').innerText = `(${Math.round(pred.away_elo)} ELO)`;

        document.getElementById('res-team-a-xg').innerText = pred.expected_home_goals.toFixed(2);
        document.getElementById('res-team-b-xg').innerText = pred.expected_away_goals.toFixed(2);

        // Win probabilities
        const winAPct = (pred.prob_home_win * 100).toFixed(1);
        const drawPct = (pred.prob_draw * 100).toFixed(1);
        const winBPct = (pred.prob_away_win * 100).toFixed(1);

        document.getElementById('lbl-prob-win-a').innerText = `${pred.home_team_name}: ${winAPct}%`;
        document.getElementById('lbl-prob-draw').innerText = `Empate: ${drawPct}%`;
        document.getElementById('lbl-prob-win-b').innerText = `${pred.away_team_name}: ${winBPct}%`;

        document.getElementById('bar-win-a').style.width = `${winAPct}%`;
        document.getElementById('bar-draw').style.width = `${drawPct}%`;
        document.getElementById('bar-win-b').style.width = `${winBPct}%`;

        const koOddsBox = document.getElementById('qualify-odds-box');
        if (isKO) {
            koOddsBox.style.display = 'block';
            document.getElementById('res-team-a-qualify-prob').innerText = (pred.prob_home_qualify * 100).toFixed(1) + '%';
            document.getElementById('res-team-b-qualify-prob').innerText = (pred.prob_away_qualify * 100).toFixed(1) + '%';
        } else {
            koOddsBox.style.display = 'none';
        }

        // Top scores
        const scoresContainer = document.getElementById('res-scores-list');
        scoresContainer.innerHTML = '';
        pred.top_scores.forEach(s => {
            const scoreCard = document.createElement('div');
            scoreCard.className = 'score-probability-card';
            scoreCard.innerHTML = `
                <span class="score-val-large">${s.home_goals} - ${s.away_goals}</span>
                <span class="score-percentage">${(s.prob * 100).toFixed(1)}%</span>
            `;
            scoresContainer.appendChild(scoreCard);
        });

        // Fetch news summaries for both teams
        try {
            document.getElementById('news-team-a-name').innerText = teamA;
            document.getElementById('news-team-b-name').innerText = teamB;

            // Fetch team A news
            const newsARes = await fetch(`/api/news?team=${encodeURIComponent(teamA)}`);
            const newsAData = await newsARes.json();
            
            const badgeA = document.getElementById('news-team-a-badge');
            badgeA.innerText = getSentimentText(newsAData.sentiment);
            badgeA.className = 'sentiment-badge-large ' + getSentimentClass(newsAData.sentiment);

            const listA = document.getElementById('news-team-a-list');
            listA.innerHTML = '';
            newsAData.headlines.forEach(hl => {
                const li = document.createElement('li');
                li.innerText = hl;
                listA.appendChild(li);
            });

            // Fetch team B news
            const newsBRes = await fetch(`/api/news?team=${encodeURIComponent(teamB)}`);
            const newsBData = await newsBRes.json();

            const badgeB = document.getElementById('news-team-b-badge');
            badgeB.innerText = getSentimentText(newsBData.sentiment);
            badgeB.className = 'sentiment-badge-large ' + getSentimentClass(newsBData.sentiment);

            const listB = document.getElementById('news-team-b-list');
            listB.innerHTML = '';
            newsBData.headlines.forEach(hl => {
                const li = document.createElement('li');
                li.innerText = hl;
                listB.appendChild(li);
            });

        } catch (newsError) {
            console.error('Error fetching team news for sandbox:', newsError);
        }

        // Show result container
        document.getElementById('sandbox-results-container').style.display = 'block';

        runBtn.innerHTML = '<i class="fa-solid fa-wand-magic-sparkles"></i> Ejecutar Predicción';
        runBtn.disabled = false;

    } catch (e) {
        console.error('Error running custom sandbox prediction:', e);
        alert('Error al calcular la predicción.');
        
        const runBtn = document.getElementById('run-sandbox-btn');
        runBtn.innerHTML = '<i class="fa-solid fa-wand-magic-sparkles"></i> Ejecutar Predicción';
        runBtn.disabled = false;
    }
}

// Stage key mapper
function getStageDisplayName(type) {
    switch (type) {
        case 'group': return 'Fase de Grupos';
        case 'r32': return 'Dieciseisavos';
        case 'r16': return 'Octavos de Final';
        case 'qf': return 'Cuartos de Final';
        case 'sf': return 'Semifinal';
        case 'third': return 'Tercer Puesto';
        case 'final': return 'Gran Final';
        default: return type;
    }
}

// Helper to translate English team placeholder labels to Spanish
function translatePlaceholderLabel(label) {
    if (!label) return "";
    
    // 1. "Winner Group X" -> "Ganador Grupo X"
    if (label.startsWith("Winner Group ")) {
        return "Ganador Grupo " + label.substring("Winner Group ".length);
    }
    
    // 2. "Runner-up Group X" -> "2do Grupo X"
    if (label.startsWith("Runner-up Group ")) {
        return "2do Grupo " + label.substring("Runner-up Group ".length);
    }
    
    // 3. "3rd Group X" -> "3ro Grupo X"
    if (label.startsWith("3rd Group ")) {
        return "3ro Grupo " + label.substring("3rd Group ".length);
    }
    
    // 4. "Winner Match X" -> "Ganador Partido X"
    if (label.startsWith("Winner Match ")) {
        return "Ganador Partido " + label.substring("Winner Match ".length);
    }
    
    // 5. "Loser Match X" -> "Perdedor Partido X"
    if (label.startsWith("Loser Match ")) {
        return "Perdedor Partido " + label.substring("Loser Match ".length);
    }
    
    return label;
}

// Initialize subtabs for the Fixture tab
function initSubTabs() {
    const subButtons = document.querySelectorAll('.subfilter-btn');
    const subContents = document.querySelectorAll('.subtab-content');

    subButtons.forEach(btn => {
        btn.addEventListener('click', () => {
            const subName = btn.dataset.subtab;
            
            subButtons.forEach(b => b.classList.remove('active'));
            subContents.forEach(c => c.classList.remove('active'));
            
            btn.classList.add('active');
            document.getElementById(`subtab-${subName}`).classList.add('active');
        });
    });
}

// Render dynamic group standings and knockout bracket
function renderTournamentFixture() {
    if (!appData.matches || appData.matches.length === 0 || !appData.teams || appData.teams.length === 0) return;

    renderBracket();
    renderGroupStandings();
}

// Helper mapping for bracket columns matching subsequent round flows
const BRACKET_MAPPING = {
    r32: ["73", "75", "74", "77", "83", "84", "81", "82", "76", "78", "79", "80", "86", "88", "85", "87"],
    r16: ["90", "89", "93", "94", "91", "92", "95", "96"],
    qf: ["97", "98", "99", "100"],
    sf: ["101", "102"],
    final: ["104", "103"]
};

function renderBracket() {
    const container = document.getElementById('bracket-container');
    if (!container) return;
    container.innerHTML = '';

    const rounds = [
        { key: 'r32', name: 'Dieciseisavos' },
        { key: 'r16', name: 'Octavos de Final' },
        { key: 'qf', name: 'Cuartos de Final' },
        { key: 'sf', name: 'Semifinal' },
        { key: 'final', name: 'Finales' }
    ];

    rounds.forEach(round => {
        const col = document.createElement('div');
        col.className = 'bracket-round-column';
        
        const header = document.createElement('div');
        header.className = 'bracket-round-header';
        header.innerText = round.name;
        col.appendChild(header);

        const matchIds = BRACKET_MAPPING[round.key];
        matchIds.forEach(id => {
            const m = appData.matches.find(match => match.id === id);
            if (!m) return;

            const card = document.createElement('div');
            card.className = 'bracket-match-card';

            const isFinished = m.finished === 'TRUE' || m.time_elapsed === 'finished';
            const isLive = m.finished === 'FALSE' && m.time_elapsed !== 'notstarted';

            let homeName = m.home_team_name_en || translatePlaceholderLabel(m.home_team_label);
            let awayName = m.away_team_name_en || translatePlaceholderLabel(m.away_team_label);

            let homeFlag = '<i class="fa-solid fa-circle-question" style="color: var(--text-secondary); font-size: 0.9rem; margin-right: 0.4rem;"></i>';
            let awayFlag = '<i class="fa-solid fa-circle-question" style="color: var(--text-secondary); font-size: 0.9rem; margin-right: 0.4rem;"></i>';

            const homeTeamObj = appData.teams.find(t => t.name_en === homeName);
            const awayTeamObj = appData.teams.find(t => t.name_en === awayName);

            if (homeTeamObj) homeFlag = `<img src="${homeTeamObj.flag}" class="team-flag" alt="${homeName}">`;
            if (awayTeamObj) awayFlag = `<img src="${awayTeamObj.flag}" class="team-flag" alt="${awayName}">`;

            let homeScore = isFinished || isLive ? m.home_score : '-';
            let awayScore = isFinished || isLive ? m.away_score : '-';

            let homeScoreVal = parseInt(m.home_score) || 0;
            let awayScoreVal = parseInt(m.away_score) || 0;

            let homeClass = 'team-row';
            let awayClass = 'team-row';

            if (isFinished) {
                if (homeScoreVal > awayScoreVal) {
                    homeClass += ' winner';
                    awayClass += ' loser';
                } else if (awayScoreVal > homeScoreVal) {
                    awayClass += ' winner';
                    homeClass += ' loser';
                }
            }

            let statusHTML = `<span>M${m.id}</span>`;
            if (isLive) {
                statusHTML = `<span class="live-badge"><span class="pulse-dot"></span> EN VIVO</span>`;
            } else if (isFinished) {
                statusHTML = `<span>Finalizado</span>`;
            } else {
                statusHTML = `<span>${m.local_date.split(' ')[0]}</span>`;
            }

            card.innerHTML = `
                <div class="bracket-match-meta">
                    ${statusHTML}
                    <span>${round.key === 'final' && m.id === '103' ? '3er Puesto' : getStageDisplayName(m.type)}</span>
                </div>
                <div class="${homeClass}">
                    <div class="team-info">
                        ${homeFlag}
                        <span class="team-name">${homeName}</span>
                    </div>
                    <span class="team-score">${homeScore}</span>
                </div>
                <div class="${awayClass}">
                    <div class="team-info">
                        ${awayFlag}
                        <span class="team-name">${awayName}</span>
                    </div>
                    <span class="team-score">${awayScore}</span>
                </div>
            `;
            col.appendChild(card);
        });

        container.appendChild(col);
    });

    // Append Champion Column
    const champCol = document.createElement('div');
    champCol.className = 'bracket-round-column';
    
    const champHeader = document.createElement('div');
    champHeader.className = 'bracket-round-header';
    champHeader.innerText = 'Campeón';
    champCol.appendChild(champHeader);

    const champBlock = document.createElement('div');
    champBlock.className = 'champion-block';

    const finalMatch = appData.matches.find(m => m.id === '104');
    let champCardHTML = `
        <div class="champion-card" style="opacity: 0.5; border-color: var(--card-border); box-shadow: none; animation: none;">
            <i class="fa-solid fa-trophy champion-trophy" style="color: var(--text-secondary); filter: none;"></i>
            <span class="champion-label" style="color: var(--text-secondary);">Por definir</span>
        </div>
    `;

    if (finalMatch && (finalMatch.finished === 'TRUE' || finalMatch.time_elapsed === 'finished')) {
        let champName = '';
        let champFlag = '';
        const homeScoreVal = parseInt(finalMatch.home_score) || 0;
        const awayScoreVal = parseInt(finalMatch.away_score) || 0;
        
        if (homeScoreVal > awayScoreVal) {
            champName = finalMatch.home_team_name_en;
        } else if (awayScoreVal > homeScoreVal) {
            champName = finalMatch.away_team_name_en;
        }
        
        const champTeamObj = appData.teams.find(t => t.name_en === champName);
        if (champTeamObj) {
            champFlag = `<img src="${champTeamObj.flag}" class="team-flag" style="width:36px; height:24px; margin-bottom: 0.2rem;" alt="${champName}">`;
            champCardHTML = `
                <div class="champion-card">
                    <i class="fa-solid fa-trophy champion-trophy"></i>
                    ${champFlag}
                    <span class="champion-name">${champName}</span>
                    <span class="champion-label">Campeón del Mundo</span>
                </div>
            `;
        }
    }
    
    champBlock.innerHTML = champCardHTML;
    champCol.appendChild(champBlock);
    container.appendChild(champCol);
}

function renderGroupStandings() {
    const container = document.getElementById('groups-container');
    if (!container) return;
    container.innerHTML = '';

    // 1. Initialize standings map
    const standings = {};
    appData.teams.forEach(t => {
        standings[t.name_en] = {
            id: t.id,
            name: t.name_en,
            flag: t.flag,
            groups: t.groups,
            played: 0,
            wins: 0,
            draws: 0,
            losses: 0,
            goalsFor: 0,
            goalsAgainst: 0,
            goalDiff: 0,
            pts: 0,
            elo: t.elo
        };
    });

    // 2. Process all group matches
    const groupMatches = appData.matches.filter(m => m.type === 'group');
    groupMatches.forEach(m => {
        const isFinished = m.finished === 'TRUE' || m.time_elapsed === 'finished';
        if (!isFinished) return;

        let homeName = m.home_team_name_en || translatePlaceholderLabel(m.home_team_label);
        let awayName = m.away_team_name_en || translatePlaceholderLabel(m.away_team_label);

        const home = standings[homeName];
        const away = standings[awayName];

        if (home && away) {
            home.played++;
            away.played++;

            const homeScore = parseInt(m.home_score) || 0;
            const awayScore = parseInt(m.away_score) || 0;

            home.goalsFor += homeScore;
            home.goalsAgainst += awayScore;
            away.goalsFor += awayScore;
            away.goalsAgainst += homeScore;

            if (homeScore > awayScore) {
                home.wins++;
                home.pts += 3;
                away.losses++;
            } else if (awayScore > homeScore) {
                away.wins++;
                away.pts += 3;
                home.losses++;
            } else {
                home.draws++;
                home.pts += 1;
                away.draws++;
                away.pts += 1;
            }
        }
    });

    // 3. Recalculate Goal Differences
    for (let key in standings) {
        standings[key].goalDiff = standings[key].goalsFor - standings[key].goalsAgainst;
    }

    // 4. Group teams by their letter
    const groups = {};
    for (let name in standings) {
        const t = standings[name];
        const letter = t.groups;
        if (!letter) continue;
        if (!groups[letter]) groups[letter] = [];
        groups[letter].push(t);
    }

    // 5. Sort each group
    const groupLetters = Object.keys(groups).sort();
    groupLetters.forEach(letter => {
        const teams = groups[letter];
        teams.sort((a, b) => {
            if (b.pts !== a.pts) return b.pts - a.pts;
            if (b.goalDiff !== a.goalDiff) return b.goalDiff - a.goalDiff;
            if (b.goalsFor !== a.goalsFor) return b.goalsFor - a.goalsFor;
            return b.elo - a.elo; // Tiebreaker
        });

        // 6. Create group card HTML
        const card = document.createElement('div');
        card.className = 'group-card';
        
        let tableRowsHTML = '';
        teams.forEach((team, idx) => {
            // Direct qualifiers are top 2
            const rowClass = idx < 2 ? 'class="advances-direct"' : '';
            tableRowsHTML += `
                <tr ${rowClass}>
                    <td style="font-weight:700; text-align:center; width:20px;">${idx + 1}</td>
                    <td>
                        <div class="team-name-cell">
                            <img src="${team.flag}" class="team-flag" style="width:20px; height:13px;" alt="${team.name}">
                            <span>${team.name}</span>
                        </div>
                    </td>
                    <td class="stat-val">${team.played}</td>
                    <td class="stat-val">${team.goalDiff > 0 ? '+' + team.goalDiff : team.goalDiff}</td>
                    <td class="pts-val">${team.pts}</td>
                </tr>
            `;
        });

        card.innerHTML = `
            <div class="group-card-title">Grupo ${letter}</div>
            <table class="group-table">
                <thead>
                    <tr>
                        <th style="text-align:center;">#</th>
                        <th>Equipo</th>
                        <th class="stat-val">PJ</th>
                        <th class="stat-val">DG</th>
                        <th class="pts-val">Pts</th>
                    </tr>
                </thead>
                <tbody>
                    ${tableRowsHTML}
                </tbody>
            </table>
        `;
        container.appendChild(card);
    });
}
