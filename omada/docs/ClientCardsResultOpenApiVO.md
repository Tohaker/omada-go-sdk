# ClientCardsResultOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rssi** | Pointer to [**ClientCardDataVO**](ClientCardDataVO.md) | RSSI distribution card data. Only present when &#39;rssi&#39; is requested. | [optional] 
**Snr** | Pointer to [**ClientCardDataVO**](ClientCardDataVO.md) | SNR distribution card data. Only present when &#39;snr&#39; is requested. | [optional] 

## Methods

### NewClientCardsResultOpenApiVO

`func NewClientCardsResultOpenApiVO() *ClientCardsResultOpenApiVO`

NewClientCardsResultOpenApiVO instantiates a new ClientCardsResultOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientCardsResultOpenApiVOWithDefaults

`func NewClientCardsResultOpenApiVOWithDefaults() *ClientCardsResultOpenApiVO`

NewClientCardsResultOpenApiVOWithDefaults instantiates a new ClientCardsResultOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRssi

`func (o *ClientCardsResultOpenApiVO) GetRssi() ClientCardDataVO`

GetRssi returns the Rssi field if non-nil, zero value otherwise.

### GetRssiOk

`func (o *ClientCardsResultOpenApiVO) GetRssiOk() (*ClientCardDataVO, bool)`

GetRssiOk returns a tuple with the Rssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssi

`func (o *ClientCardsResultOpenApiVO) SetRssi(v ClientCardDataVO)`

SetRssi sets Rssi field to given value.

### HasRssi

`func (o *ClientCardsResultOpenApiVO) HasRssi() bool`

HasRssi returns a boolean if a field has been set.

### GetSnr

`func (o *ClientCardsResultOpenApiVO) GetSnr() ClientCardDataVO`

GetSnr returns the Snr field if non-nil, zero value otherwise.

### GetSnrOk

`func (o *ClientCardsResultOpenApiVO) GetSnrOk() (*ClientCardDataVO, bool)`

GetSnrOk returns a tuple with the Snr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnr

`func (o *ClientCardsResultOpenApiVO) SetSnr(v ClientCardDataVO)`

SetSnr sets Snr field to given value.

### HasSnr

`func (o *ClientCardsResultOpenApiVO) HasSnr() bool`

HasSnr returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


