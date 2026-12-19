# CertStatVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllNum** | Pointer to **int64** | Total certs of current certificate profile. | [optional] 
**CaCertNum** | Pointer to **int64** | Total caCerts of certificate profile. | [optional] 
**ClientCertNum** | Pointer to **int64** | Total clientCerts of certificate profile. | [optional] 

## Methods

### NewCertStatVO

`func NewCertStatVO() *CertStatVO`

NewCertStatVO instantiates a new CertStatVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCertStatVOWithDefaults

`func NewCertStatVOWithDefaults() *CertStatVO`

NewCertStatVOWithDefaults instantiates a new CertStatVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllNum

`func (o *CertStatVO) GetAllNum() int64`

GetAllNum returns the AllNum field if non-nil, zero value otherwise.

### GetAllNumOk

`func (o *CertStatVO) GetAllNumOk() (*int64, bool)`

GetAllNumOk returns a tuple with the AllNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllNum

`func (o *CertStatVO) SetAllNum(v int64)`

SetAllNum sets AllNum field to given value.

### HasAllNum

`func (o *CertStatVO) HasAllNum() bool`

HasAllNum returns a boolean if a field has been set.

### GetCaCertNum

`func (o *CertStatVO) GetCaCertNum() int64`

GetCaCertNum returns the CaCertNum field if non-nil, zero value otherwise.

### GetCaCertNumOk

`func (o *CertStatVO) GetCaCertNumOk() (*int64, bool)`

GetCaCertNumOk returns a tuple with the CaCertNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaCertNum

`func (o *CertStatVO) SetCaCertNum(v int64)`

SetCaCertNum sets CaCertNum field to given value.

### HasCaCertNum

`func (o *CertStatVO) HasCaCertNum() bool`

HasCaCertNum returns a boolean if a field has been set.

### GetClientCertNum

`func (o *CertStatVO) GetClientCertNum() int64`

GetClientCertNum returns the ClientCertNum field if non-nil, zero value otherwise.

### GetClientCertNumOk

`func (o *CertStatVO) GetClientCertNumOk() (*int64, bool)`

GetClientCertNumOk returns a tuple with the ClientCertNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCertNum

`func (o *CertStatVO) SetClientCertNum(v int64)`

SetClientCertNum sets ClientCertNum field to given value.

### HasClientCertNum

`func (o *CertStatVO) HasClientCertNum() bool`

HasClientCertNum returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


