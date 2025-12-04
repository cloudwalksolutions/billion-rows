module Main where

import System.Environment (getArgs)
import qualified Data.ByteString.Lazy as BL
import qualified Data.Csv as Csv
import qualified Data.Map.Strict as Map
import qualified Data.Text as T
import qualified Data.Text.Encoding as TE
import qualified Data.Vector as V
import System.FilePath ((</>))
import Data.Time.Clock (getCurrentTime, diffUTCTime)
import Data.List (isPrefixOf)
import Control.Exception (try, SomeException)

-- Define types
type Region = T.Text
type Revenue = Double
type SalesData = Map.Map Region Revenue

-- Parse a CSV row into (Region, Quantity, Price)
parseRow :: V.Vector BL.ByteString -> Maybe (Region, Int, Revenue)
parseRow v
    | V.length v < 6 = Nothing  -- Skip malformed rows
    | otherwise =
        let region    = TE.decodeUtf8 $ BL.toStrict (v V.! 2)  -- Column 3 (Region)
            qtyStr    = TE.decodeUtf8 $ BL.toStrict (v V.! 4)  -- Column 5 (Quantity)
            priceStr  = TE.decodeUtf8 $ BL.toStrict (v V.! 5)  -- Column 6 (Price)
        in do
            qty <- readMaybe (T.unpack qtyStr)
            price <- readMaybe (T.unpack priceStr)
            return (region, qty, price)

-- Safe read function
readMaybe :: Read a => String -> Maybe a
readMaybe s = case reads s of
                [(x, "")] -> Just x
                _         -> Nothing

-- Process CSV and aggregate revenue per region
processCSV :: FilePath -> IO SalesData
processCSV filePath = do
    result <- try $ BL.readFile filePath
    case result of
        Left e -> do
            putStrLn $ "Error reading file: " ++ show (e :: SomeException)
            return Map.empty
        Right csvData ->
            case Csv.decode Csv.NoHeader csvData of
                Left err -> do
                    putStrLn $ "CSV parsing error: " ++ err
                    return Map.empty
                Right rows -> return $ V.foldl' updateRevenue Map.empty rows
  where
    updateRevenue acc row =
        case parseRow row of
            Just (region, qty, price) -> Map.insertWith (+) region (fromIntegral qty * price) acc
            Nothing -> acc  -- Ignore malformed rows

-- Display results
displayResults :: SalesData -> IO ()
displayResults salesMap = do
    putStrLn "Total Revenue by Region:"
    mapM_ (\(region, revenue) -> putStrLn $ "- " ++ T.unpack region ++ ": $" ++ show revenue) (Map.toList salesMap)

-- Main program
main :: IO ()
main = do
    args <- getArgs
    let inputFile = case args of
            (arg:_) | "--input=" `isPrefixOf` arg -> "../input/" </> drop 8 arg ++ ".csv"
            _ -> error "Usage: ./process --input=<filename_without_extension>"
    
    startTime <- getCurrentTime
    
    salesData <- processCSV inputFile
    displayResults salesData
    
    endTime <- getCurrentTime
    let elapsed = realToFrac $ diffUTCTime endTime startTime :: Double
    putStrLn $ "Total Execution Time: " ++ show elapsed ++ " seconds"
