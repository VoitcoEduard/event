"""Scripture Slip — a local-first Bible word-swap puzzle game.

The package is split into four layers:

``app.corpus``    download, repair and import the scripture translations
``app.pipeline``  the local ML pipeline that generates the word swaps
``app.game``      scoring, rounds and word tokenisation
``app.api``       the FastAPI application that serves the game
"""

__version__ = "0.1.0"
