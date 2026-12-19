# UrlFilterGlobalOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AutoUpdateAdblocker** | Pointer to **bool** | Whether auto update adblocker. | [optional] 
**BlockPage** | **bool** | blockPage should be a value as follows: false: close; true: open. | 
**BlockPageMessage** | Pointer to **string** | blockPageMessage of blockPage,when blockPage switch is open. | [optional] 
**SafeSearch** | **bool** | safeSearch should be a value as follows: false: close; true: open. | 
**SafeSearchEngine** | Pointer to **[]int32** | safeSearchEngine should be a value as follows: 0: youtube; 1: google; 2: bing; 3: duckduckgo. | [optional] 
**SupportSafeSearchEngine** | Pointer to **bool** | Whether the content filter support Safe Search Engine. | [optional] 
**UpdateTime** | Pointer to **int64** | The latest update time of adblocker database. Unit: second. | [optional] 

## Methods

### NewUrlFilterGlobalOpenApiVO

`func NewUrlFilterGlobalOpenApiVO(blockPage bool, safeSearch bool, ) *UrlFilterGlobalOpenApiVO`

NewUrlFilterGlobalOpenApiVO instantiates a new UrlFilterGlobalOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUrlFilterGlobalOpenApiVOWithDefaults

`func NewUrlFilterGlobalOpenApiVOWithDefaults() *UrlFilterGlobalOpenApiVO`

NewUrlFilterGlobalOpenApiVOWithDefaults instantiates a new UrlFilterGlobalOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAutoUpdateAdblocker

`func (o *UrlFilterGlobalOpenApiVO) GetAutoUpdateAdblocker() bool`

GetAutoUpdateAdblocker returns the AutoUpdateAdblocker field if non-nil, zero value otherwise.

### GetAutoUpdateAdblockerOk

`func (o *UrlFilterGlobalOpenApiVO) GetAutoUpdateAdblockerOk() (*bool, bool)`

GetAutoUpdateAdblockerOk returns a tuple with the AutoUpdateAdblocker field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoUpdateAdblocker

`func (o *UrlFilterGlobalOpenApiVO) SetAutoUpdateAdblocker(v bool)`

SetAutoUpdateAdblocker sets AutoUpdateAdblocker field to given value.

### HasAutoUpdateAdblocker

`func (o *UrlFilterGlobalOpenApiVO) HasAutoUpdateAdblocker() bool`

HasAutoUpdateAdblocker returns a boolean if a field has been set.

### GetBlockPage

`func (o *UrlFilterGlobalOpenApiVO) GetBlockPage() bool`

GetBlockPage returns the BlockPage field if non-nil, zero value otherwise.

### GetBlockPageOk

`func (o *UrlFilterGlobalOpenApiVO) GetBlockPageOk() (*bool, bool)`

GetBlockPageOk returns a tuple with the BlockPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockPage

`func (o *UrlFilterGlobalOpenApiVO) SetBlockPage(v bool)`

SetBlockPage sets BlockPage field to given value.


### GetBlockPageMessage

`func (o *UrlFilterGlobalOpenApiVO) GetBlockPageMessage() string`

GetBlockPageMessage returns the BlockPageMessage field if non-nil, zero value otherwise.

### GetBlockPageMessageOk

`func (o *UrlFilterGlobalOpenApiVO) GetBlockPageMessageOk() (*string, bool)`

GetBlockPageMessageOk returns a tuple with the BlockPageMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockPageMessage

`func (o *UrlFilterGlobalOpenApiVO) SetBlockPageMessage(v string)`

SetBlockPageMessage sets BlockPageMessage field to given value.

### HasBlockPageMessage

`func (o *UrlFilterGlobalOpenApiVO) HasBlockPageMessage() bool`

HasBlockPageMessage returns a boolean if a field has been set.

### GetSafeSearch

`func (o *UrlFilterGlobalOpenApiVO) GetSafeSearch() bool`

GetSafeSearch returns the SafeSearch field if non-nil, zero value otherwise.

### GetSafeSearchOk

`func (o *UrlFilterGlobalOpenApiVO) GetSafeSearchOk() (*bool, bool)`

GetSafeSearchOk returns a tuple with the SafeSearch field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSafeSearch

`func (o *UrlFilterGlobalOpenApiVO) SetSafeSearch(v bool)`

SetSafeSearch sets SafeSearch field to given value.


### GetSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) GetSafeSearchEngine() []int32`

GetSafeSearchEngine returns the SafeSearchEngine field if non-nil, zero value otherwise.

### GetSafeSearchEngineOk

`func (o *UrlFilterGlobalOpenApiVO) GetSafeSearchEngineOk() (*[]int32, bool)`

GetSafeSearchEngineOk returns a tuple with the SafeSearchEngine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) SetSafeSearchEngine(v []int32)`

SetSafeSearchEngine sets SafeSearchEngine field to given value.

### HasSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) HasSafeSearchEngine() bool`

HasSafeSearchEngine returns a boolean if a field has been set.

### GetSupportSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) GetSupportSafeSearchEngine() bool`

GetSupportSafeSearchEngine returns the SupportSafeSearchEngine field if non-nil, zero value otherwise.

### GetSupportSafeSearchEngineOk

`func (o *UrlFilterGlobalOpenApiVO) GetSupportSafeSearchEngineOk() (*bool, bool)`

GetSupportSafeSearchEngineOk returns a tuple with the SupportSafeSearchEngine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) SetSupportSafeSearchEngine(v bool)`

SetSupportSafeSearchEngine sets SupportSafeSearchEngine field to given value.

### HasSupportSafeSearchEngine

`func (o *UrlFilterGlobalOpenApiVO) HasSupportSafeSearchEngine() bool`

HasSupportSafeSearchEngine returns a boolean if a field has been set.

### GetUpdateTime

`func (o *UrlFilterGlobalOpenApiVO) GetUpdateTime() int64`

GetUpdateTime returns the UpdateTime field if non-nil, zero value otherwise.

### GetUpdateTimeOk

`func (o *UrlFilterGlobalOpenApiVO) GetUpdateTimeOk() (*int64, bool)`

GetUpdateTimeOk returns a tuple with the UpdateTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateTime

`func (o *UrlFilterGlobalOpenApiVO) SetUpdateTime(v int64)`

SetUpdateTime sets UpdateTime field to given value.

### HasUpdateTime

`func (o *UrlFilterGlobalOpenApiVO) HasUpdateTime() bool`

HasUpdateTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


